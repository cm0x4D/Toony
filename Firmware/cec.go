package main

import (
	"log"
	"time"

	"znkr.io/cec"
)

// CEC remote control keys (UI command codes) not named in znkr.io/cec.
const (
	ucPlayFunction      cec.UserControl = 0x60
	ucPausePlayFunction cec.UserControl = 0x61
)

// rawCmd is a CEC command znkr.io/cec does not implement (or encodes wrongly:
// its PhysicalAddress.Bytes returns 3 bytes instead of 2).
type rawCmd struct {
	op   cec.OpCode
	data []byte
}

func (c rawCmd) Op() cec.OpCode           { return c.op }
func (c rawCmd) Marshal() ([]byte, error) { return c.data, nil }

// fixupDevice wraps a cec.Device to repair packets that znkr.io/cec parses
// wrongly before they reach it.
type fixupDevice struct {
	cec.Device
	in <-chan cec.Packet
}

func (d fixupDevice) Receive() <-chan cec.Packet { return d.in }

// fixupPackets drops <User Control Released> messages. Per the CEC spec they
// have no operand, but znkr.io/cec requires one, logs "Incorrect data
// length" and answers the TV with a Feature Abort. Key releases are not used.
func fixupPackets(in <-chan cec.Packet) <-chan cec.Packet {
	out := make(chan cec.Packet)
	go func() {
		defer close(out)
		for p := range in {
			if p.Op == cec.OpUserControlReleased {
				continue
			}
			out <- p
		}
	}()
	return out
}

func physAddrBytes(a cec.PhysicalAddress) []byte { return []byte{byte(a >> 8), byte(a)} }

// RunCEC registers as a Playback device on a CEC adapter (e.g. /dev/cec0)
// and applies the TV remote's play, pause, fast-forward and rewind keys to
// the player in the background. Call the returned func to stop.
// mediaControl is what the remote controls: the App, which forwards to the
// video player (and ignores keys while a game runs).
type mediaControl interface {
	SetPaused(paused bool)
	TogglePause()
	Seek(sec float64)
	SetOnPlay(f func())
}

func RunCEC(devPath string, player mediaControl, seekStep time.Duration) (closeFn func(), err error) {
	dev, err := openCEC(devPath, "Toony")
	if err != nil {
		return nil, err
	}
	x, err := cec.New(fixupDevice{Device: dev, in: fixupPackets(dev.Receive())}, cec.Config{OSDName: "Toony"})
	if err != nil {
		_ = dev.Close()
		return nil, err
	}

	step := seekStep.Seconds()
	x.AddHandler(cec.HandlerFunc(func(x *cec.Cec, msg cec.Message) bool {
		switch cmd := msg.Cmd.(type) {
		case cec.UserControlPressed:
			log.Printf("cec: key %s", cmd.Pressed)
			switch cmd.Pressed {
			case cec.UcPlay, ucPlayFunction:
				player.SetPaused(false)
			case cec.UcPause, ucPausePlayFunction:
				// Many remotes have a single play/pause key that sends Pause
				// every time, so Pause also resumes when already paused.
				player.TogglePause()
			case cec.UcFastForward, cec.UcForward:
				player.Seek(step)
			case cec.UcRewind, cec.UcBackward:
				player.Seek(-step)
			default:
				log.Printf("cec: unmapped key %s", cmd.Pressed)
			}
			return true

		case cec.GiveDevicePowerStatus:
			_ = x.Reply(msg.Initiator, cec.ReportPowerStatus{Power: cec.PowerStatusOn})
			return true
		}

		switch msg.Cmd.Op() {
		case cec.OpMenuRequest:
			// Some TVs (e.g. Samsung, LG) only forward remote keys to a device
			// whose menu is "activated".
			_ = x.Reply(msg.Initiator, rawCmd{cec.OpMenuStatus, []byte{0x00}})
			return true

		case cec.OpSetStreamPath:
			// The TV switched to an input; if it is ours, we must announce
			// ourselves as the active source so the remote keys reach us.
			data, _ := msg.Cmd.Marshal()
			own := dev.GetPhysicalAddress()
			if len(data) == 2 && cec.PhysicalAddress(int(data[0])<<8|int(data[1])) == own {
				_ = x.Send(cec.Broadcast, rawCmd{cec.OpActiveSource, physAddrBytes(own)})
			}
			return true

		case cec.OpRequestActiveSource:
			// The Pi always shows something (video or the "Insert card"
			// screen), so it answers as the active source.
			_ = x.Send(cec.Broadcast, rawCmd{cec.OpActiveSource, physAddrBytes(dev.GetPhysicalAddress())})
			return true
		}
		return false
	}))
	// Answers standard queries (OSD name, etc.); everything else directly
	// addressed to us gets a Feature Abort from the library.
	x.AddHandler(cec.DefaultHandler{})

	// Wake the TV and switch it to our input whenever a video starts.
	player.SetOnPlay(func() {
		log.Printf("cec: waking TV")
		// <Image View On> turns the TV on (or leaves standby); <Active
		// Source> makes it switch to our HDMI input.
		_ = x.Send(cec.TV, rawCmd{cec.OpImageViewOn, nil})
		_ = x.Send(cec.Broadcast, rawCmd{cec.OpActiveSource, physAddrBytes(dev.GetPhysicalAddress())})
	})

	go x.Run()
	log.Printf("cec: listening on %s (logical address %s, physical address %s)",
		devPath, dev.GetLogicalAddress(), dev.GetPhysicalAddress())

	// Switch a TV that is already on to our input at startup. Only <Active
	// Source> is sent, not <Image View On>, so a TV in standby stays off.
	log.Printf("cec: announcing active source")
	_ = x.Send(cec.Broadcast, rawCmd{cec.OpActiveSource, physAddrBytes(dev.GetPhysicalAddress())})
	return func() { _ = dev.Close() }, nil
}
