package handler

import (
	"auth/internal/dto"
	"auth/internal/errors"
	"auth/internal/service"
	"auth/internal/utils/http/response"
	stdErrors "errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ChangeEmailHandler struct {
	changeEmailService service.ChangeEmailServiceInterface
}

func NewChangeEmailHandler(changeEmailService service.ChangeEmailServiceInterface) *ChangeEmailHandler {
	return &ChangeEmailHandler{changeEmailService: changeEmailService}
}

// @Summary Request email change
// @Description Verify password, then send a confirmation link to the new email address. The email is not changed until the link is confirmed via POST /api/v1/auth/email/confirm. The access token (JWT) is not affected.
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.ChangeEmailRequest true "New email and current password"
// @Success 202 {object} string "Confirmation email sent"
// @Failure 400 {object} string "Bad request"
// @Failure 401 {object} string "Unauthorized or wrong password"
// @Failure 409 {object} string "Email already taken"
// @Failure 500 {object} string "Internal server error"
// @Router /api/v1/auth/email [patch]
func (h *ChangeEmailHandler) Handle(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.ResponseWithError(c.Writer, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req dto.ChangeEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ResponseWithError(c.Writer, http.StatusBadRequest, err.Error())
		return
	}

	err := h.changeEmailService.Execute(c.Request.Context(), userID.(string), &req)
	if err != nil {
		if stdErrors.Is(err, errors.ErrorInvalidCredentials) {
			response.ResponseWithError(c.Writer, http.StatusUnauthorized, "invalid credentials")
			return
		}
		if stdErrors.Is(err, errors.ErrorEmailAlreadyExists) {
			response.ResponseWithError(c.Writer, http.StatusConflict, errors.ErrorEmailAlreadyExists.Error())
			return
		}
		if stdErrors.Is(err, errors.ErrorUserNotFound) {
			response.ResponseWithError(c.Writer, http.StatusUnauthorized, "unauthorized")
			return
		}
		log.Printf("change-email: unexpected error: %v", err)
		response.ResponseWithError(c.Writer, http.StatusInternalServerError, "internal server error")
		return
	}

	response.ResponseWithSuccess(c.Writer, http.StatusAccepted, "confirmation email sent to the new address", nil)
}
