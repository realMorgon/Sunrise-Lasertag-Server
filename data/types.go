package data

type MacAddress [6]byte

type GameEvent struct {
	EventType      byte
	Devices        map[int]Device
	Players        map[MacAddress]Player
	DeviceID       int
	PacketCounter  uint16
	Timestamp      int64
	RecieveTime    int64
	AdditionalData []byte
}
