package dto

type AvailabilityResponse struct {
	EmailAvailable    *bool `json:"email_available,omitempty"`
	UsernameAvailable *bool `json:"username_available,omitempty"`
}
