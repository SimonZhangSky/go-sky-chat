package api

var (
	BaseURL         = "http://localhost:8080"
	LoginPath       = "/api/login"
	RegisterPath    = "/api/register"
	UserProfilePath = "/api/user/profile"

	PollMessagesPath = "/api/chat/msg/page"
	SendMessagePath  = "/api/chat/msg/send"

	// WebSocket endpoint, leave empty to disable ws attempt and use polling only.
	// Example: "ws://localhost:8080/ws" or "wss://example.com/ws"
	WebsocketURL = "ws://localhost:8080/ws"
)
