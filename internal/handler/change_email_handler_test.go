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

type fakeChangeEmailService struct {
	err error
}

func (f *fakeChangeEmailService) Execute(_ context.Context, _ string, _ *dto.ChangeEmailRequest) error {
	return f.err
}

func setupChangeEmailRouter(svc *fakeChangeEmailService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewChangeEmailHandler(svc)
	r.PATCH("/email", func(c *gin.Context) {
		c.Set("userID", "550e8400-e29b-41d4-a716-446655440000")
		c.Next()
	}, h.Handle)
	return r
}

func TestChangeEmailHandler_Success(t *testing.T) {
	r := setupChangeEmailRouter(&fakeChangeEmailService{err: nil})
	body := `{"new_email":"new@example.com","password":"Password1!"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/email", strings.NewReader(body)))

	assert.Equal(t, http.StatusAccepted, rec.Code)
}

func TestChangeEmailHandler_InvalidJSON(t *testing.T) {
	r := setupChangeEmailRouter(&fakeChangeEmailService{err: nil})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/email", strings.NewReader(`{invalid`)))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestChangeEmailHandler_MissingFields(t *testing.T) {
	r := setupChangeEmailRouter(&fakeChangeEmailService{err: nil})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/email", strings.NewReader(`{"new_email":"a@b.com"}`)))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestChangeEmailHandler_InvalidEmail(t *testing.T) {
	r := setupChangeEmailRouter(&fakeChangeEmailService{err: nil})
	body := `{"new_email":"not-an-email","password":"Password1!"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/email", strings.NewReader(body)))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestChangeEmailHandler_WrongPassword(t *testing.T) {
	r := setupChangeEmailRouter(&fakeChangeEmailService{err: appErrors.ErrorInvalidCredentials})
	body := `{"new_email":"new@example.com","password":"WrongPass1!"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/email", strings.NewReader(body)))

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestChangeEmailHandler_EmailConflict(t *testing.T) {
	r := setupChangeEmailRouter(&fakeChangeEmailService{err: appErrors.ErrorEmailAlreadyExists})
	body := `{"new_email":"taken@example.com","password":"Password1!"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/email", strings.NewReader(body)))

	assert.Equal(t, http.StatusConflict, rec.Code)
}

func TestChangeEmailHandler_NoAuthContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewChangeEmailHandler(&fakeChangeEmailService{err: nil})
	r.PATCH("/email", h.Handle)

	body := `{"new_email":"new@example.com","password":"Password1!"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/email", strings.NewReader(body)))

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestChangeEmailHandler_ServiceError(t *testing.T) {
	r := setupChangeEmailRouter(&fakeChangeEmailService{err: errors.New("database unavailable")})
	body := `{"new_email":"new@example.com","password":"Password1!"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/email", strings.NewReader(body)))

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}
