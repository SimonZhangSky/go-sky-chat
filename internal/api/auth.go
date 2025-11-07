package api

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token    string `json:"token"`
	UserID   string `json:"user_id"`
	Nickname string `json:"nickname"`
	WSURL    string `json:"ws_url"`
}

// Login 登录 POST /api/login with {user,password}
func Login(req LoginRequest) (*LoginResponse, error) {
	var lr LoginResponse
	if err := DefaultClient.PostWithoutToken(LoginPath, req, &lr); err != nil {
		return nil, err
	}
	return &lr, nil
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Nickname string `json:"nickname" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Register 注册 POST /api/register with {user,password}
func Register(req RegisterRequest, token string) error {
	// 如果后端返回 data 且需要读取，可传 out；当前仅需要成功与否，所以 out 为 nil
	return DefaultClient.Post(RegisterPath, token, req, nil)
}
