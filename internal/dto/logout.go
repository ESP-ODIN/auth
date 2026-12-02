package dto

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required" example:"dGhpcy1pcy1hbi1leGFtcGxlLXJlZnJlc2gtdG9rZW4"`
}
