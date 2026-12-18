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

type fakeRegisterService struct{}

func (f fakeRegisterService) Execute(ctx context.Context, req dto.RegisterRequest) (*dto.RegisterResponse, error) {
	return &dto.RegisterResponse{}, nil
}

type stubRegisterService struct {
	resp *dto.RegisterResponse
	err  error
}

func (s stubRegisterService) Execute(ctx context.Context, req dto.RegisterRequest) (*dto.RegisterResponse, error) {
	return s.resp, s.err
}

func registerBody(password string) string {
	return `{"email":"user@odin.test","password":"` + password + `","username":"janedoe","first_name":"Jane","last_name":"Doe","date_of_birth":"1990-01-31"}`
}

func TestRegisterPasswordLength(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"72 chars", registerBody(strings.Repeat("a", 72)), http.StatusCreated},
		{"73 chars", registerBody(strings.Repeat("a", 73)), http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.POST("/register", NewRegisterHandler(fakeRegisterService{}).Handle)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(tc.body)))
			if rec.Code != tc.status {
				t.Fatalf("status %d, expected %d", rec.Code, tc.status)
			}
		})
	}
}

func TestRegisterHandler_UniqueViolation_Returns409(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := stubRegisterService{resp: nil, err: appErrors.ErrorEmailAlreadyExists}
	h := NewRegisterHandler(svc)

	r := gin.New()
	r.POST("/register", h.Handle)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/register",
		strings.NewReader(registerBody("Str0ngPass!"))))

	assert.Equal(t, http.StatusConflict, rec.Code)
	assert.Contains(t, rec.Body.String(), "email already exists")
}
