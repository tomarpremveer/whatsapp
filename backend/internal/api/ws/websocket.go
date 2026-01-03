package ws

import (
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

const (
	pongWait   = 60 * time.Second // how long server waits for pong
	pingPeriod = 54 * time.Second // how often server sends ping
)

// Thread-safe user registry
var (
	userRegistry = make(map[string]chan []byte)
	registryMu   sync.RWMutex
)

func readPump(conn *websocket.Conn, send chan []byte, userId string) {
	defer func() {
		conn.Close()
		// Remove user from registry on disconnect
		registryMu.Lock()
		delete(userRegistry, userId)
		registryMu.Unlock()
	}()

	// Set max message size (increased to 4KB)
	conn.SetReadLimit(4096)

	// If we don’t receive a pong in 60s → connection is dead
	conn.SetReadDeadline(time.Now().Add(pongWait))

	// When pong is received → extend the deadline
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}

		log.Printf("Received from %s: %s", userId, msg)

		// Echo: send message to the writePump via channel
		send <- msg
	}
}

func writePump(conn *websocket.Conn, send chan []byte) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		conn.Close()
	}()

	for {
		select {
		case message, ok := <-send:
			conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				// The hub closed the channel.
				conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			// Write the message to the peer
			log.Println("the message received is", message)
			if err := conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			// Send ping
			conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func Handler(w http.ResponseWriter, r *http.Request) {
	userId := r.URL.Query().Get("userId")

	if userId == "" {
		log.Println("Upgrade error, no auth provided")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Websocket upgrade error", err)
		return
	}

	// Create a channel for sending messages
	send := make(chan []byte, 256)

	// Register user
	registryMu.Lock()
	userRegistry[userId] = send
	registryMu.Unlock()

	log.Printf("User parsed connected: userId=%s", userId)

	// Start goroutines
	go writePump(conn, send)
	go readPump(conn, send, userId)
}
