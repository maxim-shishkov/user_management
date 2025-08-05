package handlers

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"user_management/application"
	"user_management/server/api"
	"user_management/users"
	"user_management/users/storage"
)

type UpdateRequest struct {
	ID    uuid.UUID `json:"id" validate:"required"`
	Name  *string   `json:"name"`
	Email *string   `json:"email"`
}

type Update struct {
	service *users.Service
	rq      UpdateRequest
}

func (h *Update) InitRequest(init func(any) error) error {
	if err := init(&h.rq); err != nil {
		return fmt.Errorf("can't init %T request: %w", h.rq, err)
	}

	return nil
}

func (h *Update) Handle(ctx context.Context) (any, error) {
	user := &users.User{
		ID:    h.rq.ID,
		Name:  h.rq.Name,
		Email: h.rq.Email,
	}

	if err := h.service.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("service.Update: %w", err)
	}

	return nil, nil
}

func UpdateHandler(app *application.App) func() api.Handler {
	st := storage.NewUsers(app.Db)

	return func() api.Handler {
		return &Update{
			service: users.NewService(st),
			rq:      UpdateRequest{},
		}
	}
}
