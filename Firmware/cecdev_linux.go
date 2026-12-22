//go:build linux

package main

import (
	"errors"
	"fmt"
	"log"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
	"znkr.io/cec"
)

// linuxCEC implements cec.Device on top of the Linux kernel CEC framework
// (/dev/cecX). znkr.io/cec only ships a backend for the legacy VideoCore
// firmware API, which does not exist on the Raspberry Pi 5.
//
// Struct layouts and ioctl numbers follow include/uapi/linux/cec.h.

const (
	cecMaxMsgSize  = 16
	cecMaxLogAddrs = 4

	cecModeInitiator = 0x1 << 0
	cecModeFollower  = 0x1 << 4

	cecLogAddrInvalid         = 0xff
	cecLogAddrTypePlayback    = 3
	cecPrimDevtypePlayback    = 4
	cecVersion14              = 5
	cecVendorIDNone           = 0xffffffff
	cecLogAddrsFlUnregFallbak = 1 << 0
)

// struct cec_msg (56 bytes)
type cecMsg struct {
	TxTs          uint64
	RxTs          uint64
	Len           uint32
	Timeout       uint32
	Sequence      uint32
	Flags         uint32
	Msg           [cecMaxMsgSize]byte
	Reply         uint8
	RxStatus      uint8
	TxStatus      uint8
	TxArbLostCnt  uint8
	TxNackCnt     uint8
	TxLowDriveCnt uint8
	TxErrorCnt    uint8
}

// struct cec_log_addrs (92 bytes)
type cecLogAddrs struct {
	LogAddr           [cecMaxLogAddrs]uint8
	LogAddrMask       uint16
	CecVersion        uint8
	NumLogAddrs       uint8
	VendorID          uint32
	Flags             uint32
	OsdName           [15]byte
	PrimaryDeviceType [cecMaxLogAddrs]uint8
	LogAddrType       [cecMaxLogAddrs]uint8
	AllDeviceTypes    [cecMaxLogAddrs]uint8
	Features          [cecMaxLogAddrs][12]uint8
}

// Compile-time checks that the Go structs match the kernel ABI.
var (
	_ [56]byte = [unsafe.Sizeof(cecMsg{})]byte{}
	_ [92]byte = [unsafe.Sizeof(cecLogAddrs{})]byte{}
)

// _IOC encoding (asm-generic, used by arm64): dir<<30 | size<<16 | type<<8 | nr.
func cecIoc(dir, nr, size uintptr) uintptr { return dir<<30 | size<<16 | 'a'<<8 | nr }

const (
	iocWrite = 1
	iocRead  = 2
)

var (
	cecAdapGPhysAddr = cecIoc(iocRead, 1, 2)
	cecAdapGLogAddrs = cecIoc(iocRead, 3, unsafe.Sizeof(cecLogAddrs{}))
	cecAdapSLogAddrs = cecIoc(iocRead|iocWrite, 4, unsafe.Sizeof(cecLogAddrs{}))
	cecTransmit      = cecIoc(iocRead|iocWrite, 5, unsafe.Sizeof(cecMsg{}))
	cecReceive       = cecIoc(iocRead|iocWrite, 6, unsafe.Sizeof(cecMsg{}))
	cecSMode         = cecIoc(iocWrite, 9, 4)
)

func cecIoctl(fd int, req uintptr, arg unsafe.Pointer) error {
	for {
		_, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), req, uintptr(arg))
		switch errno {
		case 0:
			return nil
		case unix.EINTR:
			continue
		default:
			return errno
		}
	}
}

type linuxCEC struct {
	fd   int
	in   chan cec.Packet
	txMu sync.Mutex

	closeOnce sync.Once
	closing   chan struct{}
	done      chan struct{}
}

// openCEC opens a CEC adapter, claims a Playback logical address named
// osdName and starts receiving messages addressed to it.
func openCEC(path, osdName string) (*linuxCEC, error) {
	fd, err := unix.Open(path, unix.O_RDWR|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	d := &linuxCEC{
		fd:      fd,
		in:      make(chan cec.Packet, 32),
		closing: make(chan struct{}),
		done:    make(chan struct{}),
	}

	mode := uint32(cecModeInitiator | cecModeFollower)
	if err := cecIoctl(fd, cecSMode, unsafe.Pointer(&mode)); err != nil {
		_ = unix.Close(fd)
		return nil, fmt.Errorf("CEC_S_MODE: %w", err)
	}
	if err := d.claimPlayback(osdName); err != nil {
		_ = unix.Close(fd)
		return nil, err
	}

	go d.receiveLoop()
	return d, nil
}

// claimPlayback configures one Playback logical address. Existing logical
// addresses (e.g. left behind by cec-ctl) are cleared first. If the TV is off
// or unplugged, the kernel claims the address once the HDMI link comes up.
func (d *linuxCEC) claimPlayback(osdName string) error {
	var cur cecLogAddrs
	if err := cecIoctl(d.fd, cecAdapGLogAddrs, unsafe.Pointer(&cur)); err != nil {
		return fmt.Errorf("CEC_ADAP_G_LOG_ADDRS: %w", err)
	}
	if cur.NumLogAddrs > 0 {
		var clear cecLogAddrs // num_log_addrs = 0 clears
		if err := cecIoctl(d.fd, cecAdapSLogAddrs, unsafe.Pointer(&clear)); err != nil {
			return fmt.Errorf("clear logical addresses: %w", err)
		}
	}

	la := cecLogAddrs{
		CecVersion:  cecVersion14,
		NumLogAddrs: 1,
		VendorID:    cecVendorIDNone,
		Flags:       cecLogAddrsFlUnregFallbak,
	}
	copy(la.OsdName[:14], osdName) // NUL-terminated, max 14 characters
	la.PrimaryDeviceType[0] = cecPrimDevtypePlayback
	la.LogAddrType[0] = cecLogAddrTypePlayback
	// Blocks until the address is claimed (only while the physical address is valid).
	if err := cecIoctl(d.fd, cecAdapSLogAddrs, unsafe.Pointer(&la)); err != nil {
		return fmt.Errorf("CEC_ADAP_S_LOG_ADDRS: %w", err)
	}
	return nil
}

func (d *linuxCEC) receiveLoop() {
	defer close(d.done)
	defer close(d.in)
	for {
		select {
		case <-d.closing:
			return
		default:
		}

		// A finite timeout lets the loop notice Close.
		msg := cecMsg{Timeout: 1000}
		err := cecIoctl(d.fd, cecReceive, unsafe.Pointer(&msg))
		if errors.Is(err, unix.ETIMEDOUT) {
			continue
		}
		if err != nil {
			log.Printf("cec: receive: %v", err)
			if errors.Is(err, unix.ENODEV) {
				return
			}
			time.Sleep(time.Second)
			continue
		}
		if msg.Len < 2 || msg.Len > cecMaxMsgSize {
			continue // poll message or malformed
		}
		d.in <- cec.Packet{
			Initiator: cec.LogicalAddr(msg.Msg[0] >> 4),
			Follower:  cec.LogicalAddr(msg.Msg[0] & 0x0f),
			Op:        cec.OpCode(msg.Msg[1]),
			Data:      append([]byte(nil), msg.Msg[2:msg.Len]...),
		}
	}
}

// Receive implements cec.Device.
func (d *linuxCEC) Receive() <-chan cec.Packet { return d.in }

// Send implements cec.Device.
func (d *linuxCEC) Send(follower cec.LogicalAddr, op cec.OpCode, payload []byte) {
	if 2+len(payload) > cecMaxMsgSize {
		log.Printf("cec: payload too long for %s", op)
		return
	}
	self := d.GetLogicalAddress()
	if self == cecLogAddrInvalid {
		// Some TVs drop the HDMI hot-plug signal in standby, so no logical
		// address can be claimed. <Image View On> may still be sent from
		// Unregistered to wake such a TV.
		if op != cec.OpImageViewOn {
			log.Printf("cec: no logical address yet, dropping %s", op)
			return
		}
		self = cec.Unregistered
	}

	msg := cecMsg{Len: uint32(2 + len(payload))}
	msg.Msg[0] = byte(self)<<4 | byte(follower)&0x0f
	msg.Msg[1] = byte(op)
	copy(msg.Msg[2:], payload)

	d.txMu.Lock()
	defer d.txMu.Unlock()
	if err := cecIoctl(d.fd, cecTransmit, unsafe.Pointer(&msg)); err != nil {
		log.Printf("cec: transmit %s to %s: %v", op, follower, err)
	}
}

// Reply implements cec.Device.
func (d *linuxCEC) Reply(follower cec.LogicalAddr, op cec.OpCode, payload []byte) {
	d.Send(follower, op, payload)
}

// GetVendorID implements cec.Device. The kernel answers vendor ID requests.
func (d *linuxCEC) GetVendorID() uint32 { return 0 }

// GetDeviceType implements cec.Device.
func (d *linuxCEC) GetDeviceType() cec.DeviceType { return cec.DeviceTypePlayback }

// GetPhysicalAddress implements cec.Device. It changes when the HDMI link
// changes, so it is read from the kernel on every call.
func (d *linuxCEC) GetPhysicalAddress() cec.PhysicalAddress {
	var pa uint16 = 0xffff
	if err := cecIoctl(d.fd, cecAdapGPhysAddr, unsafe.Pointer(&pa)); err != nil {
		log.Printf("cec: CEC_ADAP_G_PHYS_ADDR: %v", err)
	}
	return cec.PhysicalAddress(pa)
}

// GetLogicalAddress implements cec.Device. Returns 0xff while unconfigured.
func (d *linuxCEC) GetLogicalAddress() cec.LogicalAddr {
	var la cecLogAddrs
	if err := cecIoctl(d.fd, cecAdapGLogAddrs, unsafe.Pointer(&la)); err != nil || la.NumLogAddrs == 0 {
		return cecLogAddrInvalid
	}
	return cec.LogicalAddr(la.LogAddr[0])
}

// Close stops receiving and closes the adapter.
func (d *linuxCEC) Close() error {
	var err error
	d.closeOnce.Do(func() {
		close(d.closing)
		<-d.done // receiveLoop returns within the 1 s receive timeout
		err = unix.Close(d.fd)
	})
	return err
}
