package users

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Storage interface {
	GetByID(context.Context, uuid.UUID) (*User, error)
	All(context.Context) ([]User, error)
	Insert(context.Context, *User) error
	Update(context.Context, *User) error
	Delete(context.Context, uuid.UUID) error
}

type Service struct {
	storage Storage
}

func NewService(storage Storage) *Service {
	return &Service{
		storage: storage,
	}
}

func (s *Service) Create(ctx context.Context, user *User) (uuid.UUID, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, fmt.Errorf("generate uuid: %w", err)
	}
	user.ID = id

	t := time.Now()
	user.CreatedAt = t
	user.UpdatedAt = t

	if err := s.storage.Insert(ctx, user); err != nil {
		return uuid.Nil, fmt.Errorf("storage.Create: %w", err)
	}

	return id, nil
}

func (s *Service) Update(ctx context.Context, user *User) error {
	user.UpdatedAt = time.Now()

	if err := s.storage.Update(ctx, user); err != nil {
		return fmt.Errorf("storage.Update: %w", err)
	}

	return nil
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.storage.Delete(ctx, id); err != nil {
		return fmt.Errorf("storage.Delete: %w", err)
	}

	return nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (User, error) {
	user, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return User{}, fmt.Errorf("storage.GetByID: %w", err)
	}

	return *user, nil
}

func (s *Service) List(ctx context.Context) ([]User, error) {
	users, err := s.storage.All(ctx)
	if err != nil {
		return nil, fmt.Errorf("storage.GetAll: %w", err)
	}

	return users, nil
}
