package feed

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
	// Subscriptions filter. If empty, maybe global feed?
	// or specific list of dog IDs.
	// For simplicty: Single subscription target or "global"
	subscription string // "global" or dogID
}

type Hub struct {
	clients    map[*Client]bool
	broadcast  chan *Post // We broadcast actual Post structs internally
	register   chan *Client
	unregister chan *Client
	mu         sync.Mutex
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan *Post),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mu.Unlock()
		case post := <-h.broadcast:
			h.mu.Lock()
			for client := range h.clients {
				// Filter logic
				if client.subscription == "global" || client.subscription == post.DogID {

					event := struct {
						Event string `json:"event"`
						Post  *Post  `json:"post"`
					}{
						Event: "NEW_POST",
						Post:  post,
					}

					b, _ := json.Marshal(event)
					select {
					case client.send <- b:
					default:
						close(client.send)
						delete(h.clients, client)
					}
				}
			}
			h.mu.Unlock()
		}
	}
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			break
		}

		// Handle subscription message
		var msg struct {
			Type  string `json:"type"`
			DogID string `json:"dogId"` // if empty, global?
		}
		if err := json.Unmarshal(message, &msg); err == nil {
			if msg.Type == "subscribe" {
				if msg.DogID != "" {
					c.subscription = msg.DogID
				} else {
					c.subscription = "global"
				}
			}
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()
	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)
			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func (h *Hub) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("upgrade:", err)
		return
	}
	client := &Client{hub: h, conn: conn, send: make(chan []byte, 256), subscription: "global"}
	client.hub.register <- client

	go client.writePump()
	go client.readPump()
}
