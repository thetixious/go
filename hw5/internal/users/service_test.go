package users

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"hw5/internal/domain"
)

func TestServiceConcurrentCRUD(t *testing.T) {
	s := New()
	ctx := context.Background()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := fmt.Sprint(i)
			_, err := s.Create(ctx, id, domain.CreateUser{Name: "Alice", Age: i})
			if err != nil {
				t.Error(err)
				return
			}
			if err = s.Update(ctx, id, domain.User{Name: "Bob", Age: i}); err != nil {
				t.Error(err)
			}
			u, err := s.GetById(ctx, id)
			if err != nil || u.ID != id || u.Name != "Bob" {
				t.Errorf("user=%+v err=%v", u, err)
			}
		}(i)
	}
	wg.Wait()
	all, err := s.Get(ctx)
	if err != nil || len(all) != 50 {
		t.Fatalf("count=%d err=%v", len(all), err)
	}
	if err := s.Delete(ctx, "0"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetById(ctx, "0"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("error: %v", err)
	}
	if err := s.Delete(ctx, "0"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("error: %v", err)
	}
}
