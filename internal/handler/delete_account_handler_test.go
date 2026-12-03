package handler

import (
	"auth/internal/dto"
	appErrors "auth/internal/errors"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type fakeDeleteAccountService struct {
	err error
}

func (f *fakeDeleteAccountService) Execute(_ context.Context, _ string, _ *dto.DeleteAccountRequest) error {
	return f.err
}

func setupDeleteAccountRouter(svc *fakeDeleteAccountService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewDeleteAccountHandler(svc)
	r.DELETE("/account", func(c *gin.Context) {
		c.Set("userID", "550e8400-e29b-41d4-a716-446655440000")
		c.Next()
	}, h.Handle)
	return r
}

func TestDeleteAccountHandler_Success(t *testing.T) {
	r := setupDeleteAccountRouter(&fakeDeleteAccountService{err: nil})
	body := `{"password":"Password1!","delete_agents":true}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/account", strings.NewReader(body)))

	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.Empty(t, rec.Body.String())
}

func TestDeleteAccountHandler_InvalidJSON(t *testing.T) {
	r := setupDeleteAccountRouter(&fakeDeleteAccountService{err: nil})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/account", strings.NewReader(`{invalid`)))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestDeleteAccountHandler_MissingPassword(t *testing.T) {
	r := setupDeleteAccountRouter(&fakeDeleteAccountService{err: nil})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/account", strings.NewReader(`{"delete_agents":true}`)))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestDeleteAccountHandler_WrongPassword(t *testing.T) {
	r := setupDeleteAccountRouter(&fakeDeleteAccountService{err: appErrors.ErrorInvalidCredentials})
	body := `{"password":"WrongPass1!","delete_agents":false}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/account", strings.NewReader(body)))

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestDeleteAccountHandler_BadGateway(t *testing.T) {
	r := setupDeleteAccountRouter(&fakeDeleteAccountService{err: appErrors.ErrorBadGateway})
	body := `{"password":"Password1!","delete_agents":false}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/account", strings.NewReader(body)))

	assert.Equal(t, http.StatusBadGateway, rec.Code)
}

func TestDeleteAccountHandler_NoAuthContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewDeleteAccountHandler(&fakeDeleteAccountService{err: nil})
	r.DELETE("/account", h.Handle)

	body := `{"password":"Password1!","delete_agents":false}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/account", strings.NewReader(body)))

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestDeleteAccountHandler_ServiceError(t *testing.T) {
	r := setupDeleteAccountRouter(&fakeDeleteAccountService{err: errors.New("database unavailable")})
	body := `{"password":"Password1!","delete_agents":false}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/account", strings.NewReader(body)))

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}
