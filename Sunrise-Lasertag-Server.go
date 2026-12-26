package main

import (
	"bytes"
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

	slog.Info("Server started", "start_date", time.UnixMilli(startTime).Format("02.01.2006 15:04:05.000"), "start_time", startTime)

	eventChannel := make(chan data.GameEvent)

	addr, err := net.ResolveUDPAddr("udp", "192.168.4.1:9999")
	if err != nil {
		log.Fatal(err)
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	slog.Info("UDP server started")

	go runUDP(eventChannel, conn)
	go runHTTP()

	slog.Debug("Started Web Services")

	startChannels(eventChannel, conn)
}

func startChannels(eventChannel chan data.GameEvent, conn *net.UDPConn) {
	for channelEvent := range eventChannel {

		handler, exists := handlers.GameEventHandlers[channelEvent.EventType]
		if exists {

			error := handlers.ValidatePacketCounter(channelEvent)

			if error != nil && channelEvent.EventType != 0x01 {
				slog.Warn(error.Error())
				continue
			}

			if channelEvent.EventType != 0x01 {

				channelEvent.Timestamp = devices[channelEvent.DeviceID].GetBootTime() + int64(channelEvent.Timestamp)

				if devices[channelEvent.DeviceID] == nil && channelEvent.EventType != 0x01 {
					slog.Warn("Recieved Package from unknown device. Skipping...", "ip", net.UDPAddr{
						IP:   net.IPv4(192, 168, 4, byte(channelEvent.DeviceID)),
						Port: 9999,
					})
					continue
				}

				if !((channelEvent.RecieveTime-500) < channelEvent.Timestamp && channelEvent.Timestamp < (channelEvent.RecieveTime+500)) {
					slog.Warn("Invalid timestamp. Off by more than 0.5 sec to server timer. Skipping...", "global_time", channelEvent.RecieveTime)
					continue
				}
			}
			handler(players, devices, conn, channelEvent, channelEvent.AdditionalData)
		}
	}
}

func runUDP(eventChannel chan data.GameEvent, conn *net.UDPConn) {
	buf := make([]byte, 1024)

	for {
		n, RemoteAddr, err := conn.ReadFromUDP(buf)
		globalTime := time.Now().UnixMilli()
		if err != nil {
			slog.Error(err.Error())
			continue
		}
		payload := buf[:n]

		// fmt.Println("Received " + strconv.Itoa(n) + " bytes from " + RemoteAddr.String())
		// fmt.Printf("Payload: %08b\n", payload)

		id, err := strconv.Atoi(strings.Split(RemoteAddr.IP.String(), ".")[3])
		if err != nil {
			slog.Error(err.Error())
		}

		if len(payload) < 8 {
			slog.Warn("Recieved incomplete package", "length", len(payload), "ip", RemoteAddr)
			continue
		}

		eventType := payload[0]

		packetCouter := binary.LittleEndian.Uint16(payload[1:3])
		slog.Debug("Event type", "event_type", eventType)
		slog.Debug("Packet counter", "packet_count", packetCouter)

		localTime := binary.LittleEndian.Uint32(payload[4:8])
		slog.Debug("Local Time", "local_time", localTime)

		gameEvent := data.GameEvent{
			EventType:      eventType,
			Devices:        devices,
			Players:        players,
			DeviceID:       id,
			PacketCounter:  packetCouter,
			Timestamp:      int64(localTime),
			RecieveTime:    globalTime,
			AdditionalData: bytes.Clone(payload[8:]),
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
