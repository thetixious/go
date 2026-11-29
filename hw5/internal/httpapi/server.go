package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"hw5/internal/domain"
	"hw5/internal/uuid"
)

type UserService interface {
	Get(context.Context) ([]domain.User, error)
	GetById(context.Context, string) (domain.User, error)
	Create(context.Context, string, domain.CreateUser) (domain.User, error)
	Update(context.Context, string, domain.User) error
	Delete(context.Context, string) error
}
type userInput struct {
	Name *string `json:"name"`
	Age  *int    `json:"age"`
}
type server struct {
	users  UserService
	logger *slog.Logger
}

func New(service UserService, logger *slog.Logger) http.Handler {
	return (&server{users: service, logger: logger}).routes()
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
func decodeUser(w http.ResponseWriter, r *http.Request) (domain.CreateUser, error) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var input userInput
	if err := dec.Decode(&input); err != nil {
		return domain.CreateUser{}, fmt.Errorf("invalid JSON: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return domain.CreateUser{}, errors.New("body must contain one JSON object")
	}
	if input.Name == nil || strings.TrimSpace(*input.Name) == "" {
		return domain.CreateUser{}, errors.New("name is required")
	}
	if input.Age == nil || *input.Age < 0 {
		return domain.CreateUser{}, errors.New("age is required and must be non-negative")
	}
	return domain.CreateUser{Name: *input.Name, Age: *input.Age}, nil
}
func (s *server) serviceError(w http.ResponseWriter, err error) {
	if errors.Is(err, domain.ErrNotFound) {
		fail(w, http.StatusNotFound, "user not found")
		return
	}
	s.logger.Error("user service error", "error", err)
	fail(w, http.StatusInternalServerError, "internal server error")
}
func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("ok")) })
	mux.HandleFunc("GET /users", func(w http.ResponseWriter, r *http.Request) {
		users, err := s.users.Get(r.Context())
		if err != nil {
			s.serviceError(w, err)
			return
		}
		writeJSON(w, 200, users)
	})
	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		input, err := decodeUser(w, r)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		id, err := uuid.NewV7()
		if err != nil {
			fail(w, 500, "failed to generate ID")
			return
		}
		u, err := s.users.Create(r.Context(), id, input)
		if err != nil {
			s.serviceError(w, err)
			return
		}
		writeJSON(w, 200, map[string]string{"id": u.ID})
	})
	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		u, err := s.users.GetById(r.Context(), r.PathValue("id"))
		if err != nil {
			s.serviceError(w, err)
			return
		}
		writeJSON(w, 200, u)
	})
	mux.HandleFunc("PUT /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		input, err := decodeUser(w, r)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		id := r.PathValue("id")
		u := domain.User{ID: id, Name: input.Name, Age: input.Age}
		if err := s.users.Update(r.Context(), id, u); err != nil {
			s.serviceError(w, err)
			return
		}
		writeJSON(w, 200, u)
	})
	mux.HandleFunc("DELETE /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		if err := s.users.Delete(r.Context(), r.PathValue("id")); err != nil {
			s.serviceError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return s.middleware(mux)
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status != 0 {
		return
	}
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}
func (w *statusWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(200)
	}
	return w.ResponseWriter.Write(p)
}
func (s *server) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w}
		id, err := uuid.NewV7()
		if err != nil {
			id = "unavailable"
		}
		logger := s.logger.With("request_id", id)
		defer func() {
			if v := recover(); v != nil {
				logger.Error("panic", "error", fmt.Sprint(v))
				if sw.status == 0 {
					fail(sw, 500, "internal server error")
				}
			}
			status := sw.status
			if status == 0 {
				status = 200
			}
			logger.Info("request", "method", r.Method, "path", r.URL.Path, "status", status, "duration_ms", time.Since(start).Milliseconds())
		}()
		next.ServeHTTP(sw, r)
	})
}
