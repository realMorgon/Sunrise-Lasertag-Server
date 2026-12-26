package handlers

import (
	"encoding/binary"
	"errors"
	"log/slog"
	"net"
	"strconv"
	"time"

	"github.com/realMorgon/Sunrise-Lasertag-Server/data"
)

var latestCounter = make(map[int]int)

var macIPIndex = make(map[data.MacAddress]int)
var deviceLimbo = make(map[data.MacAddress]data.Device)

func ValidatePacketCounter(event data.GameEvent) error {

	var newCounter = event.PacketCounter
	var currentCounter = latestCounter[event.DeviceID]

	if newCounter <= uint16(currentCounter) {
		return errors.New("Invalid Packet Count. Skipping...")
	}

	if newCounter != uint16(currentCounter)+1 {
		slog.Warn("Packet Counter sequence incomplete.", "current_counter", currentCounter, "new_counter", newCounter)
	}

	latestCounter[event.DeviceID] = int(newCounter)

	return nil
}

var GameEventHandlers = map[byte]func(players map[data.MacAddress]data.Player, devices map[int]data.Device, conn *net.UDPConn, eventData data.GameEvent, additionalData []byte){

	//0x01: SyncEvent: Gerät verbindet sich mit dem Server
	0x01: func(players map[data.MacAddress]data.Player, devices map[int]data.Device, conn *net.UDPConn, eventData data.GameEvent, additionalData []byte) {

		currentTime := time.Now().UnixMilli()

		syncData, err := data.NewSyncData(additionalData)
		if err != nil {
			slog.Error(err.Error())
			return
		}

		if oldDevice, exists := devices[eventData.DeviceID]; exists && oldDevice.GetMAC() != syncData.Mac {
			deviceLimbo[oldDevice.GetMAC()] = oldDevice

			slog.Info("Device moved to limbo", "mac", oldDevice.GetMAC(), "id", eventData.DeviceID)

			delete(macIPIndex, oldDevice.GetMAC())
			delete(devices, eventData.DeviceID)
		}

		if device, exists := devices[eventData.DeviceID]; exists && device.GetMAC() == syncData.Mac {
			// Gerät bereits im Spiel, behält ID
			device.SetBootTime(currentTime - int64(syncData.TimeDifference))
			slog.Info("Device reconnected", "mac", syncData.Mac, "id", eventData.DeviceID)
		} else if oldID, exists := macIPIndex[syncData.Mac]; exists {

			// Gerät bereits im Spiel, neue, freie ID
			devices[eventData.DeviceID] = devices[oldID]
			delete(devices, oldID)
			devices[eventData.DeviceID].SetBootTime(currentTime - int64(syncData.TimeDifference))

			macIPIndex[syncData.Mac] = eventData.DeviceID

			slog.Info("Device reconnected, new id", "mac", syncData.Mac, "id", eventData.DeviceID)
		} else if device, exists := deviceLimbo[syncData.Mac]; exists {

			// Gerät bereits im Spiel, neue, vorher belegte ID
			devices[eventData.DeviceID] = device
			delete(deviceLimbo, syncData.Mac)
			devices[eventData.DeviceID].SetBootTime(currentTime - int64(syncData.TimeDifference))

			macIPIndex[syncData.Mac] = eventData.DeviceID
			slog.Info("Device returns from limbo", "mac", syncData.Mac, "id", eventData.DeviceID)
		} else {

			// === Gerät ist neu im Spiel ===
			devices[eventData.DeviceID] = data.NewDevice(syncData.Mac, syncData.DeviceType, currentTime-int64(syncData.TimeDifference))
			slog.Info("New device connected", "id", strconv.Itoa(eventData.DeviceID), "boot_time", currentTime-int64(syncData.TimeDifference), "global_time", currentTime)

			if syncData.DeviceType == 0x32 {
				players[syncData.Mac] = data.NewPlayer(eventData.DeviceID)

				slog.Debug("Spieler aktualisiert", "players", players)
			}

			macIPIndex[syncData.Mac] = eventData.DeviceID
		}

		addr := &net.UDPAddr{
			IP:   net.IPv4(192, 168, 4, byte(eventData.DeviceID)),
			Port: 9999,
		}

		msg := []byte{0x02, 0, 0}
		binary.LittleEndian.PutUint16(msg[1:], uint16(latestCounter[eventData.DeviceID]))

		if _, err := conn.WriteToUDP(msg, addr); err != nil {
			slog.Error("Sync Counter sync error", "err", err)
		}

		slog.Info("Resynchronised packet counter", "device_id", eventData.DeviceID, "counter", latestCounter[eventData.DeviceID])

	},

	//shooting
	0x11: func(players map[data.MacAddress]data.Player, devices map[int]data.Device, conn *net.UDPConn, eventData data.GameEvent, additionalData []byte) {
		// Plan: making an array with x last shots. Comparing the hits against and when confirming, removing it from the list.
		// Every time a (x+1) shot registers, the oldest one gets removed and is counted as a miss
		// (will only be reliable if only relevant for end of game statistic. if used for midgame feedback it may take very long for a miss to register as such)
	},

	//getting hit
	0x12: func(players map[data.MacAddress]data.Player, devices map[int]data.Device, conn *net.UDPConn, eventData data.GameEvent, additionalData []byte) {

	},
}
