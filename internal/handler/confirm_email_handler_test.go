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

type fakeConfirmEmailService struct {
	err error
}

func (f *fakeConfirmEmailService) Execute(_ context.Context, _ *dto.ConfirmEmailRequest) error {
	return f.err
}

func setupConfirmEmailRouter(svc *fakeConfirmEmailService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewConfirmEmailHandler(svc)
	r.POST("/email/confirm", h.Handle)
	return r
}

func TestConfirmEmailHandler_Success(t *testing.T) {
	r := setupConfirmEmailRouter(&fakeConfirmEmailService{err: nil})
	body := `{"token":"some-valid-token"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/email/confirm", strings.NewReader(body)))

	assert.Equal(t, http.StatusNoContent, rec.Code)
}

func TestConfirmEmailHandler_InvalidJSON(t *testing.T) {
	r := setupConfirmEmailRouter(&fakeConfirmEmailService{err: nil})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/email/confirm", strings.NewReader(`{invalid`)))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestConfirmEmailHandler_MissingToken(t *testing.T) {
	r := setupConfirmEmailRouter(&fakeConfirmEmailService{err: nil})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/email/confirm", strings.NewReader(`{}`)))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestConfirmEmailHandler_InvalidToken(t *testing.T) {
	r := setupConfirmEmailRouter(&fakeConfirmEmailService{err: appErrors.ErrorInvalidOrExpiredToken})
	body := `{"token":"bad-token"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/email/confirm", strings.NewReader(body)))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestConfirmEmailHandler_EmailConflict(t *testing.T) {
	r := setupConfirmEmailRouter(&fakeConfirmEmailService{err: appErrors.ErrorEmailAlreadyExists})
	body := `{"token":"some-token"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/email/confirm", strings.NewReader(body)))

	assert.Equal(t, http.StatusConflict, rec.Code)
}

func TestConfirmEmailHandler_ServiceError(t *testing.T) {
	r := setupConfirmEmailRouter(&fakeConfirmEmailService{err: errors.New("database unavailable")})
	body := `{"token":"some-token"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/email/confirm", strings.NewReader(body)))

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}
