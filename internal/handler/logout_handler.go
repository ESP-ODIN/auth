package handler

import (
	"auth/internal/dto"
	"auth/internal/service"
	"auth/internal/utils/http/response"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LogoutHandler struct {
	logoutService service.LogoutServiceInterface
}

func NewLogoutHandler(logoutService service.LogoutServiceInterface) *LogoutHandler {
	return &LogoutHandler{logoutService: logoutService}
}

// @Summary Logout
// @Description Revoke a refresh token to log out. The access token (JWT) remains valid until it expires, as JWTs are stateless. Use ?all=true to revoke all refresh tokens for the user (logout from all devices).
// @Tags Authentication
// @Accept json
// @Security BearerAuth
// @Param all query bool false "Revoke all refresh tokens for the user"
// @Param request body dto.LogoutRequest true "Refresh token to revoke"
// @Success 204 "Logged out successfully"
// @Failure 400 {object} string "Bad request"
// @Failure 401 {object} string "Unauthorized"
// @Failure 500 {object} string "Internal server error"
// @Router /api/v1/auth/logout [post]
func (h *LogoutHandler) Handle(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.ResponseWithError(c.Writer, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req dto.LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ResponseWithError(c.Writer, http.StatusBadRequest, err.Error())
		return
	}

	revokeAll := c.Query("all") == "true"

	if err := h.logoutService.Execute(c.Request.Context(), userID.(string), &req, revokeAll); err != nil {
		log.Printf("logout: unexpected error: %v", err)
		response.ResponseWithError(c.Writer, http.StatusInternalServerError, "internal server error")
		return
	}

	c.Writer.WriteHeader(http.StatusNoContent)
}
