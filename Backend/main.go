package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/echo_command/models"
	"github.com/gorilla/websocket"
)

var upgarder = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func processCommand(msg string) string {
	msg = strings.TrimSpace(msg)

	if msg == "" {
		return "Empty message received"
	}

	if msg == "time" {
		return time.Now().Format(time.RFC1123)
	}

	if strings.HasPrefix(msg, "reverse ") {
		text := strings.TrimPrefix(msg, "reverse")

		runes := []rune(text)

		for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
			runes[i], runes[j] = runes[j], runes[i]
		}

		return string(runes)
	}

	if strings.HasPrefix(msg, "uppercase ") {
		text := strings.TrimPrefix(msg, "uppercase ")

		return strings.ToUpper(text)
	}

	return fmt.Sprintf("Echo : %s", msg)
}

func handler(w http.ResponseWriter, r *http.Request) {
	log.Println("Client trying to connect")

	conn, err := upgarder.Upgrade(w, r, nil)

	if err != nil {
		log.Println("Upgrade Error :", err)
		return
	}

	defer conn.Close()

	log.Println("Client Connected!")

	for {
		_, payload, err := conn.ReadMessage()

		if err != nil {
			log.Println("Read Error: ", err)
			return
		}

		log.Println("Received :", string(payload))

		var request models.Request

		err = json.Unmarshal(payload, &request)

		if err != nil {
			log.Println("JSON Error", err)

			errResponse := models.Response{
				Request:  "",
				Response: "Invalid JSON",
			}

			jsonData, _ := json.Marshal(errResponse)

			conn.WriteMessage(websocket.TextMessage, jsonData)

			continue
		}

		reply := processCommand(request.Message)

		response := models.Response{
			Request:  request.Message,
			Response: reply,
		}

		jsonData, err := json.Marshal(response)

		if err != nil {
			log.Println("Marshal Error :", err)
			return
		}

		err = conn.WriteMessage(websocket.TextMessage, jsonData)

		if err != nil {
			log.Println("Write Error :", err)
			return
		}
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", healthHandler)
	http.HandleFunc("/ws", handler)
	log.Println("WebSocket Server Running On :" + port)

	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal("Server Error :", err)
	}
}
