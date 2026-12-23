package handlers

import (
	"bytes"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"net/http/httptest"
	"swiflet-backend/internal/models"
	"testing"
)

func TestProfileBoundaries(t *testing.T) {
	gin.SetMode(gin.TestMode)
	users := NewUserHandler(nil)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_id", 1) })
	r.GET("/users/:id", users.GetUser)
	r.PATCH("/users/:id", users.UpdateUser)
	r.DELETE("/users/:id", users.DeleteUser)
	r.POST("/register", NewAuthHandler(nil, nil).Register)
	for _, tc := range []struct {
		method, path, body string
		want               int
	}{{"GET", "/users/2", "", 403}, {"DELETE", "/users/2", "", 403}, {"PATCH", "/users/2", `{}`, 403}, {"PATCH", "/users/1", `{"role":1}`, 400}, {"PATCH", "/users/1", `{"status":1}`, 400}, {"POST", "/register", `{"name":"Test","email":"guest@example.invalid","password":"` + uuid.NewString() + `","role":1}`, 400}} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body)))
		if w.Code != tc.want {
			t.Errorf("%s %s: %d", tc.method, tc.path, w.Code)
		}
	}
	body, _ := json.Marshal(models.User{Password: uuid.NewString()})
	if bytes.Contains(body, []byte("password")) {
		t.Fatal("password field serialized")
	}
}
