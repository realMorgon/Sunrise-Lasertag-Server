package handlers

import (
	"fmt"
	"log"
	"strconv"

	"github.com/realMorgon/Sunrise-Lasertag-Server/data"
)

var macIPIndex = make(map[data.MacAddress]int)
var deviceLimbo = make(map[data.MacAddress]data.Device)

var Handlers = map[byte]func(players map[data.MacAddress]data.Player, devices map[int]data.Device, eventData data.GameEvent, additionalData []byte){
	//0x01: Gerät verbindet sich mit dem Server
	0x01: func(players map[data.MacAddress]data.Player, devices map[int]data.Device, eventData data.GameEvent, additionalData []byte) {

		syncData, ok := data.NewSyncData(additionalData)
		if !ok {
			log.Fatal("Sync Package not enough data")
			return
		}

		// Gerät bereits im Spiel, behält ID
		if device, exists := devices[eventData.DeviceID]; exists && device.GetMAC() == syncData.Mac {
			device.SetTimeDifference(syncData.TimeDifference)
			fmt.Println("Mac: " + strconv.Itoa(eventData.DeviceID) + " ist wieder onine")
			return
		}

		// Gerät bereits im Spiel, neue, freie ID
		if oldID, exists := macIPIndex[syncData.Mac]; exists {
			devices[eventData.DeviceID] = devices[oldID]
			delete(devices, oldID)
			devices[eventData.DeviceID].SetTimeDifference(syncData.TimeDifference)

			macIPIndex[syncData.Mac] = eventData.DeviceID

			fmt.Println("Mac: " + strconv.Itoa(eventData.DeviceID) + " ist wieder onine, jetzt mit der ID: " + strconv.Itoa(eventData.DeviceID))
			return
		}

		// Gerät bereits im Spiel, neue, vorher belegte ID
		if device, exists := deviceLimbo[syncData.Mac]; exists {
			devices[eventData.DeviceID] = device
			delete(deviceLimbo, syncData.Mac)
			devices[eventData.DeviceID].SetTimeDifference(syncData.TimeDifference)

			macIPIndex[syncData.Mac] = eventData.DeviceID
			fmt.Println("Mac: " + strconv.Itoa(eventData.DeviceID) + " wurde aus dem Limbo geholt, jetzt mit der ID: " + strconv.Itoa(eventData.DeviceID))
			return
		}

		// === Gerät ist neu im Spiel ===

		// Adresse war mal belegt

		if oldDevice, exists := devices[eventData.DeviceID]; exists && oldDevice.GetMAC() != syncData.Mac {
			deviceLimbo[oldDevice.GetMAC()] = oldDevice

			delete(macIPIndex, oldDevice.GetMAC())
			delete(devices, eventData.DeviceID)

			fmt.Println("ID: " + strconv.Itoa(eventData.DeviceID) + " wurde in den Limbo verschoben")
		}

		devices[eventData.DeviceID] = data.NewDevice(syncData.Mac, syncData.DeviceType, syncData.TimeDifference)
		fmt.Println("ID: " + strconv.Itoa(eventData.DeviceID) + " beginnt bei " + strconv.FormatInt(int64(syncData.TimeDifference), 10) + " mills")

		if syncData.DeviceType == 0x32 {
			players[syncData.Mac] = data.NewPlayer(eventData.DeviceID)

			fmt.Println(players)
		}

		macIPIndex[syncData.Mac] = eventData.DeviceID

	},

	//shooting
	0x11: func(players map[data.MacAddress]data.Player, devices map[int]data.Device, eventData data.GameEvent, additionalData []byte) {
		// Plan: making an array with x last shots. Comparing the hits against and when confirming, removing it from the list.
		// Every time a (x+1) shot registers, the oldest one gets removed and is counted as a miss
		// (will only be reliable if only relevant for end of game statistic. if used for midgame feedback it may take very long for a miss to register as such)
	},

	//getting hit
	0x12: func(players map[data.MacAddress]data.Player, devices map[int]data.Device, eventData data.GameEvent, additionalData []byte) {

	},
}
