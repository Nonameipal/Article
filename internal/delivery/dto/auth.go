package dto

type SignInRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type SignInResponse struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
}
