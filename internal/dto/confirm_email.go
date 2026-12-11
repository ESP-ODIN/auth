package dto

type ConfirmEmailRequest struct {
	Token string `json:"token" binding:"required"`
}
