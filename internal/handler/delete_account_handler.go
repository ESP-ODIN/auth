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

type DeleteAccountHandler struct {
	deleteAccountService service.DeleteAccountServiceInterface
}

func NewDeleteAccountHandler(deleteAccountService service.DeleteAccountServiceInterface) *DeleteAccountHandler {
	return &DeleteAccountHandler{deleteAccountService: deleteAccountService}
}

// @Summary Delete account
// @Description Permanently delete the authenticated user's account. Calls marketplace and social services before deleting. If an upstream service is unreachable, responds 502 and the account is not deleted.
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.DeleteAccountRequest true "Password confirmation and agent deletion choice"
// @Success 204 "Account deleted"
// @Failure 400 {object} string "Bad request"
// @Failure 401 {object} string "Unauthorized or wrong password"
// @Failure 502 {object} string "Upstream service unavailable"
// @Failure 500 {object} string "Internal server error"
// @Router /api/v1/auth/account [delete]
func (h *DeleteAccountHandler) Handle(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.ResponseWithError(c.Writer, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req dto.DeleteAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ResponseWithError(c.Writer, http.StatusBadRequest, err.Error())
		return
	}

	err := h.deleteAccountService.Execute(c.Request.Context(), userID.(string), &req)
	if err != nil {
		if stdErrors.Is(err, errors.ErrorInvalidCredentials) {
			response.ResponseWithError(c.Writer, http.StatusUnauthorized, "invalid credentials")
			return
		}
		if stdErrors.Is(err, errors.ErrorUserNotFound) {
			response.ResponseWithError(c.Writer, http.StatusUnauthorized, "unauthorized")
			return
		}
		if stdErrors.Is(err, errors.ErrorBadGateway) {
			log.Printf("delete-account: %v", err)
			response.ResponseWithError(c.Writer, http.StatusBadGateway, "an upstream service is unavailable, please try again later")
			return
		}
		log.Printf("delete-account: unexpected error: %v", err)
		response.ResponseWithError(c.Writer, http.StatusInternalServerError, "internal server error")
		return
	}

	c.Writer.WriteHeader(http.StatusNoContent)
}
