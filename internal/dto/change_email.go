package dto

type ChangeEmailRequest struct {
	NewEmail string `json:"new_email" binding:"required,email" example:"new@example.com"`
	Password string `json:"password"  binding:"required,min=8,max=72" example:"Str0ngPassw0rd!"`
}
