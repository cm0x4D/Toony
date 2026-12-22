//go:build !linux

package main

import (
	"errors"

	"znkr.io/cec"
)

// linuxCEC is only available on Linux; this stub keeps the package building
// on other systems (e.g. for development on macOS).
type linuxCEC struct{ cec.Device }

func openCEC(path, osdName string) (*linuxCEC, error) {
	return nil, errors.New("HDMI CEC is only supported on Linux")
}

func (d *linuxCEC) Close() error { return nil }
