package users

import (
	"context"
	"errors"
	"sync"

	"hw5/internal/domain"
)

type Service struct {
	mu    sync.RWMutex
	users map[string]domain.User
}

func New() *Service { return &Service{users: make(map[string]domain.User)} }
func (s *Service) Get(ctx context.Context) ([]domain.User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]domain.User, 0, len(s.users))
	for _, u := range s.users {
		result = append(result, u)
	}
	return result, nil
}
func (s *Service) GetById(ctx context.Context, id string) (domain.User, error) {
	if err := ctx.Err(); err != nil {
		return domain.User{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[id]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return u, nil
}
func (s *Service) Create(ctx context.Context, id string, input domain.CreateUser) (domain.User, error) {
	if err := ctx.Err(); err != nil {
		return domain.User{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[id]; ok {
		return domain.User{}, errors.New("user ID already exists")
	}
	u := domain.User{ID: id, Name: input.Name, Age: input.Age}
	s.users[id] = u
	return u, nil
}
func (s *Service) Update(ctx context.Context, id string, u domain.User) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[id]; !ok {
		return domain.ErrNotFound
	}
	u.ID = id
	s.users[id] = u
	return nil
}
func (s *Service) Delete(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[id]; !ok {
		return domain.ErrNotFound
	}
	delete(s.users, id)
	return nil
}
