package main

import (
	"encoding/binary"
	"fmt"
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

	fmt.Println("Beep boop beep beep boop...")
	fmt.Println("Server started at " + time.Now().String() + " which is equal to " + strconv.FormatInt(startTime, 10) + " mills")

	eventChannel := make(chan data.GameEvent)

	go runUDP(eventChannel)
	go runHTTP()

	for event := range eventChannel {
		handler, exists := handlers.Handlers[event.EventType]
		if exists {
			handler(players, devices, event, event.AdditionalData)
		}
	}

}

func runUDP(eventChannel chan data.GameEvent) {
	fmt.Println("UDP server started")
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
		if err != nil {
			log.Fatal(err)
		}
		payload := buf[:n]

		fmt.Println("Received " + strconv.Itoa(n) + " bytes from " + RemoteAddr.String())
		fmt.Printf("Payload: %08b\n", payload)

		id, err := strconv.Atoi(strings.Split(RemoteAddr.IP.String(), ".")[3])
		if err != nil {
			log.Fatal(err)
		}

		eventType := payload[0]
		fmt.Printf("Event type: %d\n", eventType)
		packetCouter := binary.LittleEndian.Uint16(payload[1:3])
		fmt.Printf("Packet counter: %d\n", packetCouter)
		timestamp := binary.LittleEndian.Uint32(payload[4:8])
		fmt.Printf("Timestamp: %d\n", timestamp)

		gameEvent := data.GameEvent{
			EventType:      eventType,
			Devices:        devices,
			Players:        players,
			DeviceID:       id,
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
		fmt.Println("Anfrage erhalten!")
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
	return startTime + int64(clienttime) - int64(devices[clientid].GetTimeDifference())
}
