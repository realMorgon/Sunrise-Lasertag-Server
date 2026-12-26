package data

import (
	"encoding/binary"
	"errors"
	"net"
)

// ===== EVENT TYPES =====

type SyncData struct {
	Mac            MacAddress
	DeviceType     uint8
	TimeDifference uint32
	Connection     *net.UDPConn
}

func NewSyncData(b []byte) (*SyncData, error) {
	if len(b) < 12 {
		return nil, errors.New("Sync Data: Invalid input data")
	}
	return &SyncData{
		Mac:            MacAddress(b[:6]),
		DeviceType:     uint8(b[6]),
		TimeDifference: binary.LittleEndian.Uint32(b[8:12]),
	}, nil
}

type ShootData struct {
}

type HitData struct {
	ShootDeviceID int
}
