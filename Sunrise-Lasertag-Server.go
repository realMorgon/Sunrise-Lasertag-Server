package main

import (
	"encoding/binary"
	"flag"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"log"
	"net"

	"github.com/gin-gonic/gin"

	"github.com/realMorgon/Sunrise-Lasertag-Server/data"
	"github.com/realMorgon/Sunrise-Lasertag-Server/handlers"
)

var players = make(map[data.MacAddress]data.Player)
var devices = make(map[int]data.Device)

var startTime = time.Now().UnixMilli()

func main() {

	debug := flag.Bool("debug", false, "Debug-Logs anzeigen")
	flag.Parse()

	level := slog.LevelInfo
	if *debug {
		level = slog.LevelDebug
	}

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout,
		&slog.HandlerOptions{Level: level})))

	slog.Info("Beep boop beep beep boop...")

	slog.Debug("Enabled debug messages")

	slog.Info("Server started", "start_date", time.UnixMilli(startTime).Format("12.12.2012 12:12:12.123"), "start_time", startTime)

	eventChannel := make(chan data.GameEvent)

	go runUDP(eventChannel)
	go runHTTP()

	slog.Debug("Started Web Services")

	startChannels(eventChannel)
}

func startChannels(eventChannel chan data.GameEvent) {
	for ChannelEvent := range eventChannel {
		handler, exists := handlers.GameEventHandlers[ChannelEvent.EventType]
		if exists {

			handler(players, devices, ChannelEvent, ChannelEvent.AdditionalData)
		}
	}
}

func runUDP(eventChannel chan data.GameEvent) {
	slog.Info("UDP server started")
	addr, err := net.ResolveUDPAddr("udp", "192.168.4.1:9999")
	if err != nil {
		log.Fatal(err)
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	buf := make([]byte, 1024)

	for {
		n, RemoteAddr, err := conn.ReadFromUDP(buf)
		globalTime := time.Now().UnixMilli()
		if err != nil {
			slog.Error(err.Error())
		}
		payload := buf[:n]

		// fmt.Println("Received " + strconv.Itoa(n) + " bytes from " + RemoteAddr.String())
		// fmt.Printf("Payload: %08b\n", payload)

		id, err := strconv.Atoi(strings.Split(RemoteAddr.IP.String(), ".")[3])
		if err != nil {
			slog.Error(err.Error())
		}

		eventType := payload[0]
		packetCouter := binary.LittleEndian.Uint16(payload[1:3])
		slog.Debug("Event type", "event_type", eventType)
		slog.Debug("Packet counter", "packet_count", packetCouter)

		localTime := binary.LittleEndian.Uint32(payload[4:8])
		slog.Debug("Local Time", "local_time", localTime)

		var timestamp int64

		if eventType != 0x01 {

			timestamp = calculateTime(id, localTime)

			if !((globalTime-500) < timestamp && timestamp < (globalTime+500)) {
				slog.Warn("Invalid timestamp. Off by more than 0.5 sec to server timer. Skipping...", "global_time", globalTime, "local_time", localTime)
				continue
			}
		} else {
			timestamp = int64(localTime)
		}

		gameEvent := data.GameEvent{
			EventType:      eventType,
			Devices:        devices,
			Players:        players,
			DeviceID:       id,
			PacketCounter:  packetCouter,
			Timestamp:      timestamp,
			AdditionalData: payload[8:],
		}

		eventChannel <- gameEvent
	}
}

func runHTTP() {
	router := gin.Default()

	// Statische Dateien servieren (CSS, JS, etc.)
	router.Static("/static", "./static")

	// Landing Page (index.html)
	router.StaticFile("/", "./static/index.html")

	router.GET("/api/test", func(context *gin.Context) {
		slog.Debug("Anfrage erhalten!")
		context.String(200, "Anfrage erhalten!")
	})

	// router.POST("/api/hit/send", func(c *gin.Context) {
	// 	clientId, _ := strconv.Atoi(c.Query("id"))
	// 	time, _ := strconv.Atoi(c.Query("time"))
	// 	clientTime := int64(time)
	// 	c.String(200, "Du hast ID: "+strconv.Itoa(clientId)+" und TIME: "+strconv.Itoa(int(clientTime))+" (Clienttime) als Schuss gesendet")

	// 	servertime := calculateTime(clientId, clientTime)
	// 	fmt.Println("ID: " + strconv.Itoa(clientId) + " schießt bei " + strconv.FormatInt(servertime, 10) + " mills")
	// })

	// router.POST("/api/hit/recieve", func(c *gin.Context) {
	// 	clientId, _ := strconv.Atoi(c.Query("my_id"))
	// 	hitertId, _ := strconv.Atoi(c.Query("their_id"))
	// 	time, _ := strconv.Atoi(c.Query("time"))
	// 	clientTime := int64(time)
	// 	c.String(200, "Du hast EIGENE_ID: "+strconv.Itoa(clientId)+", FREMDE_ID: "+strconv.Itoa(hitertId)+" und TIME: "+strconv.Itoa(int(clientTime))+" (Clienttime) als Treffer gesendet")

	// 	servertime := calculateTime(clientId, clientTime)
	// 	fmt.Println("ID: " + strconv.Itoa(clientId) + " wurde von ID: " + strconv.Itoa(hitertId) + " bei " + strconv.FormatInt(servertime, 10) + " mills getroffen")

	// 	players[clientId].DealDamage(1)
	// })

	router.Run("192.168.4.1:5000")
}

func calculateTime(clientid int, clienttime uint32) int64 {
	return devices[clientid].GetBootTime() + int64(clienttime)
}
