package handler

import (
	"auth/internal/service"
	"auth/internal/utils/http/response"
	"log"
	"net/http"
	"net/mail"
	"strings"

	"github.com/gin-gonic/gin"
)

type AvailabilityHandler struct {
	availabilityService service.AvailabilityServiceInterface
}

func NewAvailabilityHandler(availabilityService service.AvailabilityServiceInterface) *AvailabilityHandler {
	return &AvailabilityHandler{availabilityService: availabilityService}
}

// @Summary Check email and/or username availability
// @Description Check whether an email and/or username is available for registration. Only the requested fields are returned. At least one query parameter is required.
// @Tags Authentication
// @Produce json
// @Param email query string false "Email to check" example("jane@example.com")
// @Param username query string false "Username to check" example("janedoe")
// @Success 200 {object} dto.AvailabilityResponse "Availability result"
// @Failure 400 {object} string "No parameter provided or invalid format"
// @Failure 500 {object} string "Internal server error"
// @Router /api/v1/auth/availability [get]
func (h *AvailabilityHandler) Handle(c *gin.Context) {
	email := strings.TrimSpace(c.Query("email"))
	username := strings.TrimSpace(c.Query("username"))

	if email == "" && username == "" {
		response.ResponseWithError(c.Writer, http.StatusBadRequest, "at least one of 'email' or 'username' query parameter is required")
		return
	}

	if email != "" {
		email = strings.ToLower(email)
		if _, err := mail.ParseAddress(email); err != nil {
			response.ResponseWithError(c.Writer, http.StatusBadRequest, "invalid email format")
			return
		}
	}

	if username != "" {
		if len(username) < 3 || len(username) > 50 {
			response.ResponseWithError(c.Writer, http.StatusBadRequest, "username must be between 3 and 50 characters")
			return
		}
	}

	resp, err := h.availabilityService.Check(c.Request.Context(), email, username)
	if err != nil {
		log.Printf("availability: unexpected error: %v", err)
		response.ResponseWithError(c.Writer, http.StatusInternalServerError, "internal server error")
		return
	}

	response.ResponseWithSuccess(c.Writer, http.StatusOK, "availability checked", resp)
}
