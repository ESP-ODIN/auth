package handler

import (
	"auth/internal/dto"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type fakeLogoutService struct {
	err        error
	calledAll  bool
	calledWith string
}

func (f *fakeLogoutService) Execute(_ context.Context, userID string, _ *dto.LogoutRequest, revokeAll bool) error {
	f.calledWith = userID
	f.calledAll = revokeAll
	return f.err
}

func setupLogoutRouter(svc *fakeLogoutService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewLogoutHandler(svc)
	r.POST("/logout", func(c *gin.Context) {
		c.Set("userID", "550e8400-e29b-41d4-a716-446655440000")
		c.Next()
	}, h.Handle)
	return r
}

func TestLogoutHandler_Success(t *testing.T) {
	svc := &fakeLogoutService{}
	r := setupLogoutRouter(svc)
	body := `{"refresh_token":"some-token"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/logout", strings.NewReader(body)))

	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.Empty(t, rec.Body.String())
	assert.False(t, svc.calledAll)
}

func TestLogoutHandler_RevokeAll(t *testing.T) {
	svc := &fakeLogoutService{}
	r := setupLogoutRouter(svc)
	body := `{"refresh_token":"some-token"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/logout?all=true", strings.NewReader(body)))

	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.True(t, svc.calledAll)
}

func TestLogoutHandler_InvalidJSON(t *testing.T) {
	svc := &fakeLogoutService{}
	r := setupLogoutRouter(svc)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/logout", strings.NewReader(`{invalid`)))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestLogoutHandler_MissingRefreshToken(t *testing.T) {
	svc := &fakeLogoutService{}
	r := setupLogoutRouter(svc)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/logout", strings.NewReader(`{}`)))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestLogoutHandler_NoAuthContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewLogoutHandler(&fakeLogoutService{})
	r.POST("/logout", h.Handle)

	body := `{"refresh_token":"some-token"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/logout", strings.NewReader(body)))

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestLogoutHandler_ServiceError(t *testing.T) {
	svc := &fakeLogoutService{err: errors.New("database unavailable")}
	r := setupLogoutRouter(svc)
	body := `{"refresh_token":"some-token"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/logout", strings.NewReader(body)))

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}
