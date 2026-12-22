package websocket

import (
	"bytes"
	"encoding/json"
	"log"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/kwisnia/inzynierka-backend/internal/api/chat"
	"github.com/kwisnia/inzynierka-backend/internal/api/middleware"
)

const (
	// Time allowed to write a message to the peer.
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer.
	pongWait = 60 * time.Second

	// Send pings to peer with this period. Must be less than pongWait.
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer.
	maxMessageSize = 512
)

var (
	newline = []byte{'\n'}
	space   = []byte{' '}
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return middleware.IsAllowedOrigin(r.Header.Get("Origin"))
	},
}

// Client is a middleman between the websocket connection and the hub.
type Client struct {
	hub *Hub

	// The websocket connection.
	conn *websocket.Conn

	// Buffered channel of outbound messages.
	send chan []byte

	userID uint
}

// readPump pumps messages from the websocket connection to the hub.
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error { c.conn.SetReadDeadline(time.Now().Add(pongWait)); return nil })
	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("websocket error: %v", err)
			}
			break
		}
		message = bytes.TrimSpace(bytes.ReplaceAll(message, newline, space))
		obj, err := VerifyIncomingMessage(message)
		if err != nil {
			log.Println(err)
			continue
		}
		receiverFloat, ok := obj.Data["receiver"].(float64)
		if !ok || receiverFloat <= 0 || receiverFloat != math.Trunc(receiverFloat) || math.IsNaN(receiverFloat) || math.IsInf(receiverFloat, 0) {
			continue
		}
		content, ok := obj.Data["content"].(string)
		if !ok || strings.TrimSpace(content) == "" {
			continue
		}
		receiverID := uint(receiverFloat)

		savedMsg, err := chat.SaveNewMessage(c.userID, chat.MessageForm{
			Receiver: receiverID,
			Content:  content,
		})
		if err != nil {
			log.Printf("failed to save chat message: %v", err)
			continue
		}

		receiverMessageJSON, err := chat.PrepareWebSocketMessage(c.userID, savedMsg)
		if err != nil {
			log.Printf("failed to prepare chat message: %v", err)
			continue
		}
		c.hub.Send <- &Message{
			SenderID:   c.userID,
			ReceiverID: receiverID,
			Data:       receiverMessageJSON,
		}

		confirmationMessage, err := json.Marshal(map[string]any{
			"messageType": "successfulMessageSend",
			"message":     savedMsg,
		})
		if err != nil {
			log.Printf("failed to marshal confirmation message: %v", err)
			continue
		}
		c.hub.Send <- &Message{
			ReceiverID: c.userID,
			Data:       confirmationMessage,
		}
	}
}

// writePump pumps messages from the hub to the websocket connection.
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()
	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
