package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"hw5/internal/domain"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"hw5/internal/users"
)

func TestUsers(t *testing.T) {
	s := &server{users: users.New(), logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	h := s.routes()
	request := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		return w
	}
	for _, body := range []string{`{}`, `{"name":" ","age":1}`, `{"name":"A","age":-1}`, `{"name":"A"}`, `{"name":"A","age":1} {}`} {
		if w := request("POST", "/users", body); w.Code != 400 {
			t.Fatalf("invalid %s: %d", body, w.Code)
		}
	}
	w := request("POST", "/users", `{"name":"Alice","age":30}`)
	if w.Code != 200 {
		t.Fatal(w.Body)
	}
	var result map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	id := result["id"]
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(id) {
		t.Fatal(id)
	}
	if w = request("GET", "/users/"+id, ""); w.Code != 200 || !strings.Contains(w.Body.String(), "Alice") {
		t.Fatal(w.Code, w.Body)
	}
	if w = request("PUT", "/users/"+id, `{"name":"Bob","age":0}`); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	if w = request("GET", "/users", ""); !strings.Contains(w.Body.String(), "Bob") {
		t.Fatal(w.Body)
	}
	if w = request("DELETE", "/users/"+id, ""); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if w = request("GET", "/users/"+id, ""); w.Code != 404 {
		t.Fatal(w.Code)
	}
}
func TestMiddleware(t *testing.T) {
	var logs bytes.Buffer
	s := server{logger: slog.New(slog.NewJSONHandler(&logs, nil))}
	h := s.middleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("oops") }))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/panic", nil))
	if w.Code != 500 {
		t.Fatal(w.Code)
	}
	if !strings.Contains(logs.String(), `"request_id"`) || !strings.Contains(logs.String(), `"status":500`) {
		t.Fatal(logs.String())
	}
}

type failingService struct{ UserService }

func (f failingService) Get(context.Context) ([]domain.User, error) {
	return nil, errors.New("storage failure")
}
func TestServiceError(t *testing.T) {
	h := New(failingService{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/users", nil))
	if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "storage failure") {
		t.Fatalf("status=%d body=%s", w.Code, w.Body)
	}
}
