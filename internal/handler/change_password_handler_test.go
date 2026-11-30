package handler

import (
	"auth/internal/dto"
	appErrors "auth/internal/errors"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type fakeChangePasswordService struct {
	err error
}

func (f fakeChangePasswordService) Execute(_ context.Context, _ string, _ *dto.ChangePasswordRequest) error {
	return f.err
}

func setupChangePasswordRouter(svc *fakeChangePasswordService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewChangePasswordHandler(svc)
	r.PATCH("/password", func(c *gin.Context) {
		c.Set("userID", "550e8400-e29b-41d4-a716-446655440000")
		c.Next()
	}, h.Handle)
	return r
}

func TestChangePasswordHandler_Success(t *testing.T) {
	r := setupChangePasswordRouter(&fakeChangePasswordService{err: nil})
	body := `{"current_password":"OldPass123!","new_password":"NewPass123!"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/password", strings.NewReader(body)))

	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.Empty(t, rec.Body.String())
}

func TestChangePasswordHandler_InvalidJSON(t *testing.T) {
	r := setupChangePasswordRouter(&fakeChangePasswordService{err: nil})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/password", strings.NewReader(`{invalid`)))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestChangePasswordHandler_MissingFields(t *testing.T) {
	r := setupChangePasswordRouter(&fakeChangePasswordService{err: nil})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/password", strings.NewReader(`{"current_password":"Old123!!"}`)))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestChangePasswordHandler_NewPasswordTooShort(t *testing.T) {
	r := setupChangePasswordRouter(&fakeChangePasswordService{err: nil})
	body := `{"current_password":"OldPass123!","new_password":"short"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/password", strings.NewReader(body)))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestChangePasswordHandler_NewPasswordTooLong(t *testing.T) {
	r := setupChangePasswordRouter(&fakeChangePasswordService{err: nil})
	body := `{"current_password":"OldPass123!","new_password":"` + strings.Repeat("a", 73) + `"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/password", strings.NewReader(body)))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestChangePasswordHandler_WrongCurrentPassword(t *testing.T) {
	r := setupChangePasswordRouter(&fakeChangePasswordService{err: appErrors.ErrorInvalidCredentials})
	body := `{"current_password":"WrongPass1!","new_password":"NewPass123!"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/password", strings.NewReader(body)))

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestChangePasswordHandler_SamePassword(t *testing.T) {
	r := setupChangePasswordRouter(&fakeChangePasswordService{err: appErrors.ErrorSamePassword})
	body := `{"current_password":"SamePass1!","new_password":"SamePass1!"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/password", strings.NewReader(body)))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestChangePasswordHandler_NoAuthContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewChangePasswordHandler(&fakeChangePasswordService{err: nil})
	r.PATCH("/password", h.Handle)

	body := `{"current_password":"OldPass123!","new_password":"NewPass123!"}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/password", strings.NewReader(body)))

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}
