package state

import (
	"go-sky-chat/internal/api"
	"sync"
)

type User struct {
	UserId   string
	Nickname string
}

// Session holds global client state
type Session struct {
	mu       sync.RWMutex
	Token    string
	User     *User
	Messages []api.Message
}

var s *Session

// InitSession initializes the global session. Call once at app start.
func InitSession() {
	if s == nil {
		s = &Session{}
	}
}

// GetSession returns the pointer to the singleton session.
func GetSession() *Session {
	if s == nil {
		InitSession()
	}
	return s
}

func SetAuth(token string, user User) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Token = token
	s.User = &user
}

func ClearAuth() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Token = ""
	s.User = nil
	s.Messages = nil
}

func AddMessage(m api.Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// simple dedupe by ID
	if len(s.Messages) > 0 && s.Messages[len(s.Messages)-1].ID == m.ID {
		return
	}
	s.Messages = append(s.Messages, m)
}

func SetMessages(msgs []api.Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Messages = msgs
}

func GetMessages() []api.Message {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c := make([]api.Message, len(s.Messages))
	copy(c, s.Messages)
	return c
}

func GetToken() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Token
}

func GetUser() *User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.User
}
