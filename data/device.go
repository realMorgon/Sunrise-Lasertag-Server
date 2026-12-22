package data

import (
	"fmt"
)

type Device interface {
	GetTimeDifference() uint32
	SetTimeDifference(timeDifference uint32)
	GetType() uint8
	GetMAC() MacAddress
}

type device struct {
	mac        MacAddress
	time       uint32
	deviceType uint8
}

func NewDevice(mac MacAddress, deviceType uint8, timeDifference uint32) Device {
	d := &device{
		mac:        mac,
		time:       timeDifference,
		deviceType: deviceType,
	}
	fmt.Println("Neues Gerät erstellt: Time =", d.time, ", Type =", d.deviceType)
	return d
}

func (d *device) GetTimeDifference() uint32 {
	return d.time
}

func (d *device) GetType() uint8 {
	return d.deviceType
}

func (d *device) GetMAC() MacAddress {
	return d.mac
}

func (d *device) SetTimeDifference(timeDifference uint32) {
	d.time = timeDifference
}
