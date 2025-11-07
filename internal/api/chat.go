package api

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

type Message struct {
	ID        uint64    `json:"id"`
	UUID      string    `json:"uuid"`
	UserID    string    `json:"user_id"`
	AnonName  string    `json:"anon_name"`
	MsgType   string    `json:"msg_type"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// GetMessages 获取消息列表 GET /api/chat/messages (with optional token)
func GetMessages(token string, earlyMsgID *uint64) ([]Message, error) {
	limit := 20
	var url string
	if earlyMsgID != nil {
		url = fmt.Sprintf("%s?limit=%d&early_msg_id=%d", PollMessagesPath, limit, earlyMsgID)
	} else {
		url = fmt.Sprintf("%s?limit=%d", PollMessagesPath, limit)
	}
	var msgs []Message
	err := DefaultClient.Get(url, token, &msgs)
	if err != nil {
		return nil, err
	}
	return msgs, nil
}

type SendMessageRequest struct {
	MsgType  string `json:"msg_type" binding:"required"`
	Content  string `json:"content"  binding:"required"`
	AnonName string `json:"anon_name"`
}

// SendMessage 发送消息 POST /api/chat/send
func SendMessage(token string, req SendMessageRequest) (*Message, error) {
	var msg Message
	err := DefaultClient.Post(SendMessagePath, token, req, &msg)
	if err != nil {
		return nil, err
	}
	log.Println("Sent message:", msg)

	return &msg, nil
}

// DialWebsocket connects to configured WebSocket and returns the connection (or error).
// If WebsocketURL is empty, returns error.
func DialWebsocket() (*websocket.Conn, *http.Response, error) {
	if WebsocketURL == "" {
		return nil, nil, fmt.Errorf("websocket url not configured")
	}
	dialer := websocket.DefaultDialer
	conn, resp, err := dialer.Dial(WebsocketURL, nil)
	return conn, resp, err
}
