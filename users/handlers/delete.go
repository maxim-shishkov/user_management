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

type DeleteRequest struct {
	Id uuid.UUID `json:"id" validate:"required"`
}

type Delete struct {
	service *users.Service
	rq      DeleteRequest
}

func (h *Delete) InitRequest(init func(any) error) error {
	if err := init(&h.rq); err != nil {
		return fmt.Errorf("can't init %T request: %w", h.rq, err)
	}

	return nil
}

func (h *Delete) Handle(ctx context.Context) (any, error) {
	if err := h.service.Delete(ctx, h.rq.Id); err != nil {
		return nil, fmt.Errorf("service.Delete: %w", err)
	}

	return nil, nil
}

func DeleteHandler(app *application.App) func() api.Handler {
	st := storage.NewUsers(app.Db)

	return func() api.Handler {
		return &Delete{
			service: users.NewService(st),
			rq:      DeleteRequest{},
		}
	}
}
