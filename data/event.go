package data

import "encoding/binary"

// ===== GENERAL EVENT =====

type GameEvent struct {
	EventType      byte
	Devices        map[int]Device
	Players        map[MacAddress]Player
	DeviceID       int
	AdditionalData []byte
}

// ===== EVENT TYPES =====

type SyncData struct {
	Mac            MacAddress
	DeviceType     uint8
	TimeDifference uint32
}

func NewSyncData(b []byte) (*SyncData, bool) {
	if len(b) < 12 {
		return nil, false
	}
	return &SyncData{
		Mac:            MacAddress(b[:6]),
		DeviceType:     uint8(b[6]),
		TimeDifference: binary.LittleEndian.Uint32(b[8:12]),
	}, true
}

type ShootData struct {
}

type HitData struct {
	ShootDeviceID int
}
