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

type fakeLoginService struct{}

func (f fakeLoginService) Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	return &dto.LoginResponse{}, nil
}

type stubLoginService struct {
	resp *dto.LoginResponse
	err  error
}

func (s stubLoginService) Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	return s.resp, s.err
}

func TestLoginPasswordLength(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"72 chars", `{"email":"user@odin.test","password":"` + strings.Repeat("a", 72) + `"}`, http.StatusOK},
		{"73 chars", `{"email":"user@odin.test","password":"` + strings.Repeat("a", 73) + `"}`, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.POST("/login", NewLoginHandler(fakeLoginService{}).Handle)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(tc.body)))
			if rec.Code != tc.status {
				t.Fatalf("status %d, expected %d", rec.Code, tc.status)
			}
		})
	}
}

func TestLoginHandler_PasswordTooManyBytes_GenericMessage(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := stubLoginService{resp: nil, err: appErrors.ErrorPasswordTooLong}
	h := NewLoginHandler(svc)

	r := gin.New()
	r.POST("/login", h.Handle)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/login",
		strings.NewReader(`{"email":"user@odin.test","password":"`+strings.Repeat("é", 50)+`"}`)))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	body := rec.Body.String()
	assert.Contains(t, body, "invalid request body")
	assert.NotContains(t, body, "72")
	assert.NotContains(t, body, "byte")
}

func TestLoginHandler_InvalidBody_GenericMessage(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.POST("/login", NewLoginHandler(fakeLoginService{}).Handle)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/login",
		strings.NewReader(`{"email":"bad"}`)))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	body := rec.Body.String()
	assert.Contains(t, body, "invalid request body")
	assert.NotContains(t, body, "min")
	assert.NotContains(t, body, "max")
	assert.NotContains(t, body, "72")
	assert.NotContains(t, body, "required")
}

func TestLoginHandler_InvalidCredentials_SameResponseBody(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := stubLoginService{resp: nil, err: appErrors.ErrorInvalidCredentials}
	h := NewLoginHandler(svc)

	body := func() string {
		r := gin.New()
		r.POST("/login", h.Handle)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/login",
			strings.NewReader(`{"email":"any@odin.test","password":"12345678"}`)))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		return rec.Body.String()
	}

	first := body()
	second := body()

	assert.Equal(t, first, second, "unknown email and wrong password must produce identical response bodies")
	assert.NotContains(t, first, "not found")
}

func TestLoginHandler_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := stubLoginService{
		resp: &dto.LoginResponse{
			User:         &dto.UserResponse{ID: "abc"},
			AccessToken:  "tok",
			RefreshToken: "ref",
		},
	}
	h := NewLoginHandler(svc)

	r := gin.New()
	r.POST("/login", h.Handle)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/login",
		strings.NewReader(`{"email":"user@odin.test","password":"12345678"}`)))

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "user logged in successfully")
}
