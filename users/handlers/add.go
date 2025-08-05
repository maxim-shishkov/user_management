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

type AddRequest struct {
	Name  *string `json:"name"`
	Email *string `json:"email"`
}

type AddResponse struct {
	Id uuid.UUID `json:"id"`
}

type Add struct {
	service *users.Service
	rq      AddRequest
}

func (h *Add) InitRequest(init func(any) error) error {
	if err := init(&h.rq); err != nil {
		return fmt.Errorf("can't init %T request: %w", h.rq, err)
	}

	return nil
}

func (h *Add) Handle(ctx context.Context) (any, error) {
	user := &users.User{
		Name:  h.rq.Name,
		Email: h.rq.Email,
	}

	id, err := h.service.Create(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("service.Create: %w", err)
	}

	return AddResponse{Id: id}, nil
}

func AddHandler(app *application.App) func() api.Handler {
	st := storage.NewUsers(app.Db)

	return func() api.Handler {
		return &Add{
			service: users.NewService(st),
			rq:      AddRequest{},
		}
	}
}
