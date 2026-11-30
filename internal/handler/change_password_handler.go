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

type ChangePasswordHandler struct {
	changePasswordService service.ChangePasswordServiceInterface
}

func NewChangePasswordHandler(changePasswordService service.ChangePasswordServiceInterface) *ChangePasswordHandler {
	return &ChangePasswordHandler{
		changePasswordService: changePasswordService,
	}
}

// @Summary Change user password
// @Description Change the authenticated user's password. Requires the current password and a new password. Revokes all refresh tokens.
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.ChangePasswordRequest true "Current and new password"
// @Success 204 "Password changed successfully"
// @Failure 400 {object} string "Validation error or same password"
// @Failure 401 {object} string "Unauthorized or wrong current password"
// @Failure 500 {object} string "Internal server error"
// @Router /api/v1/auth/password [patch]
func (h *ChangePasswordHandler) Handle(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.ResponseWithError(c.Writer, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ResponseWithError(c.Writer, http.StatusBadRequest, err.Error())
		return
	}

	err := h.changePasswordService.Execute(c.Request.Context(), userID.(string), &req)
	if err != nil {
		if stdErrors.Is(err, errors.ErrorInvalidCredentials) {
			response.ResponseWithError(c.Writer, http.StatusUnauthorized, "invalid credentials")
			return
		}
		if stdErrors.Is(err, errors.ErrorSamePassword) {
			response.ResponseWithError(c.Writer, http.StatusBadRequest, errors.ErrorSamePassword.Error())
			return
		}
		if stdErrors.Is(err, errors.ErrorUserNotFound) {
			response.ResponseWithError(c.Writer, http.StatusUnauthorized, "unauthorized")
			return
		}
		log.Printf("change-password: unexpected error: %v", err)
		response.ResponseWithError(c.Writer, http.StatusInternalServerError, "internal server error")
		return
	}

	c.Writer.WriteHeader(http.StatusNoContent)
}
