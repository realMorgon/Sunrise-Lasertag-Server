package data

import (
	"log/slog"
)

type Device interface {
	GetBootTime() int64
	SetBootTime(bootTime int64)
	GetType() uint8
	GetMAC() MacAddress
}

type device struct {
	macAddress MacAddress
	bootTime   int64
	deviceType uint8
}

func NewDevice(mac MacAddress, deviceType uint8, bootTime int64) Device {
	d := &device{
		macAddress: mac,
		bootTime:   bootTime,
		deviceType: deviceType,
	}
	slog.Info("Neues Gerät erstellt: Boot Time, Device Type", "time", d.bootTime, "type", d.deviceType)
	return d
}

func (d *device) GetBootTime() int64 {
	return d.bootTime
}

func (d *device) GetType() uint8 {
	return d.deviceType
}

func (d *device) GetMAC() MacAddress {
	return d.macAddress
}

func (d *device) SetBootTime(timeDifference int64) {
	d.bootTime = timeDifference
}
