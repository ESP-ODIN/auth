package dto

type DeleteAccountRequest struct {
	Password     string `json:"password"      binding:"required,min=8,max=72" example:"Str0ngPassw0rd!"`
	DeleteAgents bool   `json:"delete_agents"`
}
