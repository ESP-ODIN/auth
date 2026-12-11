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

type ConfirmEmailHandler struct {
	confirmEmailService service.ConfirmEmailServiceInterface
}

func NewConfirmEmailHandler(confirmEmailService service.ConfirmEmailServiceInterface) *ConfirmEmailHandler {
	return &ConfirmEmailHandler{
		confirmEmailService: confirmEmailService,
	}
}

// @Summary Confirm email change
// @Description Validate the email change token received by email and update the user's email address
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.ConfirmEmailRequest true "Email change confirmation token"
// @Success 204 "Email updated successfully"
// @Failure 400 {object} string "Invalid or expired token"
// @Failure 409 {object} string "Email already taken"
// @Failure 500 {object} string "Internal server error"
// @Router /api/v1/auth/email/confirm [post]
func (h *ConfirmEmailHandler) Handle(c *gin.Context) {
	var req dto.ConfirmEmailRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.ResponseWithError(c.Writer, http.StatusBadRequest, err.Error())
		return
	}

	err := h.confirmEmailService.Execute(c.Request.Context(), &req)
	if err != nil {
		if stdErrors.Is(err, errors.ErrorInvalidOrExpiredToken) {
			response.ResponseWithError(c.Writer, http.StatusBadRequest, errors.ErrorInvalidOrExpiredToken.Error())
			return
		}
		if stdErrors.Is(err, errors.ErrorEmailAlreadyExists) {
			response.ResponseWithError(c.Writer, http.StatusConflict, errors.ErrorEmailAlreadyExists.Error())
			return
		}
		log.Printf("confirm-email: unexpected error: %v", err)
		response.ResponseWithError(c.Writer, http.StatusInternalServerError, "internal server error")
		return
	}

	c.Writer.WriteHeader(http.StatusNoContent)
}
