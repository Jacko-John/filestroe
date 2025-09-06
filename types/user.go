package types

type UserInfo struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	Phone        string `json:"phone"`
	SignUpAt     string `json:"signup_at"`
	LastActiveAt string `json:"last_active_at"`
	Status       string `json:"status"`
}

type UserClaims struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
