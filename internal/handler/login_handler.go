package handler

import (
	"auth/internal/dto"
	appErrors "auth/internal/errors"
	"auth/internal/service"
	"auth/internal/utils/http/response"
	stdErrors "errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LoginHandler struct {
	LoginServiceImpl service.LoginServiceInterface
}

func NewLoginHandler(loginService service.LoginServiceInterface) *LoginHandler {
	return &LoginHandler{
		LoginServiceImpl: loginService,
	}
}

// @Summary Login a user
// @Description Login a user and return a JWT
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "User login data"
// @Success 200 {object} dto.LoginResponse "User logged in successfully"
// @Failure 400 {object} response.ErrorResponse "Invalid request body or password exceeds 72 bytes"
// @Failure 401 {object} response.ErrorResponse "Invalid credentials (unknown email, wrong password, or inactive account)"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/auth/login [post]
func (h *LoginHandler) Handle(c *gin.Context) {
	var req dto.LoginRequest

	// 1. Validation automatique via les tags binding du DTO
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("login: validation error: %v", err)
		response.ResponseWithError(c.Writer, http.StatusBadRequest, "invalid request body")
		return
	}

	// 2. Appel du service métier
	loginResponse, err := h.LoginServiceImpl.Login(c.Request.Context(), &req)
	if err != nil {
		switch {
		case stdErrors.Is(err, appErrors.ErrorPasswordTooLong):
			response.ResponseWithError(c.Writer, http.StatusBadRequest, "invalid request body")
		case stdErrors.Is(err, appErrors.ErrorInvalidCredentials):
			response.ResponseWithError(c.Writer, http.StatusUnauthorized, err.Error())
		default:
			response.ResponseWithError(c.Writer, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	// 3. Réponse en cas de succès (200 OK pour login)
	response.ResponseWithSuccess(c.Writer, http.StatusOK, "user logged in successfully", loginResponse)
}
