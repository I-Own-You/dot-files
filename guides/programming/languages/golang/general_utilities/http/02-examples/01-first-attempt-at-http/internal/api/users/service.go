package users

import (
	"context"
	"errors"
	"strings"
)

var ErrNameRequired = errors.New("name is required")

// service files are for app logic (also called business logic of the app)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Create(ctx context.Context, name string) (User, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return User{}, ErrNameRequired
	}

	return s.repo.Create(ctx, User{Name: name})
}

func (s *Service) Get(ctx context.Context, id int) (User, error) {
	return s.repo.Get(ctx, id)
}
