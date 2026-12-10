package service

import (
	"context"
	"net/mail"
	"strings"

	"task1/internal/repository"
	"task1/model/user"
)

type ValidationError struct{ Fields map[string]string }

func (e *ValidationError) Error() string { return "validation failed" }

type UserInput struct{ Name, Email string }

type UserService struct {
	repo repository.UserRepository 
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (in *UserInput) validate() map[string]string {
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.TrimSpace(in.Email)
	errs := map[string]string{}
	if in.Name == "" {
		errs["name"] = "is required"
	} else if len(in.Name) > 100 {
		errs["name"] = "must be at most 100 characters"
	}
	if in.Email == "" {
		errs["email"] = "is required"
	} else if _, err := mail.ParseAddress(in.Email); err != nil {
		errs["email"] = "must be a valid email address"
	}
	return errs
}

func (s *UserService) Create(ctx context.Context, in UserInput) (user.User, error) {
	if errs := in.validate(); len(errs) > 0 {
		return user.User{}, &ValidationError{Fields: errs}
	}
	return s.repo.Create(ctx, user.User{Name: in.Name, Email: in.Email})
}

func (s *UserService) List(ctx context.Context) ([]user.User, error) {
	return s.repo.List(ctx)
}

func (s *UserService) Get(ctx context.Context, id string) (user.User, error) {
	return s.repo.Get(ctx, id)
}

func (s *UserService) Update(ctx context.Context, id string, in UserInput) (user.User, error) {
	if errs := in.validate(); len(errs) > 0 {
		return user.User{}, &ValidationError{Fields: errs}
	}
	return s.repo.Update(ctx, user.User{ID: id, Name: in.Name, Email: in.Email})
}

func (s *UserService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}