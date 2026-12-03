package handler

import (
	"auth/internal/dto"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeAvailabilityService struct {
	resp *dto.AvailabilityResponse
	err  error
}

func (f *fakeAvailabilityService) Check(_ context.Context, _, _ string) (*dto.AvailabilityResponse, error) {
	return f.resp, f.err
}

func boolPtr(v bool) *bool { return &v }

func setupAvailabilityRouter(svc *fakeAvailabilityService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewAvailabilityHandler(svc)
	r.GET("/availability", h.Handle)
	return r
}

func TestAvailabilityHandler_EmailOnly(t *testing.T) {
	svc := &fakeAvailabilityService{resp: &dto.AvailabilityResponse{EmailAvailable: boolPtr(true)}}
	r := setupAvailabilityRouter(svc)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/availability?email=test@example.com", nil))

	assert.Equal(t, http.StatusOK, rec.Code)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	data := body["data"].(map[string]interface{})
	assert.Equal(t, true, data["email_available"])
	assert.Nil(t, data["username_available"])
}

func TestAvailabilityHandler_UsernameOnly(t *testing.T) {
	svc := &fakeAvailabilityService{resp: &dto.AvailabilityResponse{UsernameAvailable: boolPtr(false)}}
	r := setupAvailabilityRouter(svc)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/availability?username=janedoe", nil))

	assert.Equal(t, http.StatusOK, rec.Code)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	data := body["data"].(map[string]interface{})
	assert.Nil(t, data["email_available"])
	assert.Equal(t, false, data["username_available"])
}

func TestAvailabilityHandler_BothParams(t *testing.T) {
	svc := &fakeAvailabilityService{resp: &dto.AvailabilityResponse{EmailAvailable: boolPtr(true), UsernameAvailable: boolPtr(true)}}
	r := setupAvailabilityRouter(svc)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/availability?email=test@example.com&username=janedoe", nil))

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestAvailabilityHandler_NoParams(t *testing.T) {
	svc := &fakeAvailabilityService{}
	r := setupAvailabilityRouter(svc)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/availability", nil))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestAvailabilityHandler_InvalidEmail(t *testing.T) {
	svc := &fakeAvailabilityService{}
	r := setupAvailabilityRouter(svc)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/availability?email=not-an-email", nil))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestAvailabilityHandler_UsernameTooShort(t *testing.T) {
	svc := &fakeAvailabilityService{}
	r := setupAvailabilityRouter(svc)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/availability?username=ab", nil))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestAvailabilityHandler_UsernameTooLong(t *testing.T) {
	svc := &fakeAvailabilityService{}
	r := setupAvailabilityRouter(svc)
	rec := httptest.NewRecorder()
	long := make([]byte, 51)
	for i := range long {
		long[i] = 'a'
	}
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/availability?username="+string(long), nil))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestAvailabilityHandler_ServiceError(t *testing.T) {
	svc := &fakeAvailabilityService{err: errors.New("database unavailable")}
	r := setupAvailabilityRouter(svc)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/availability?email=test@example.com", nil))

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}
