package dto

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"          example:"OldStr0ngPass!"`
	NewPassword     string `json:"new_password"     binding:"required,min=8,max=72" example:"NewStr0ngPass!"`
}
