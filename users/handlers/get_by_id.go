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

type ByIdRequest struct {
	Id uuid.UUID `json:"id" validate:"required"`
}

type ByIdResponse struct {
	User users.User `json:"user"`
}

type ById struct {
	service *users.Service
	rq      ByIdRequest
}

func (h *ById) InitRequest(init func(any) error) error {
	if err := init(&h.rq); err != nil {
		return fmt.Errorf("can't init %T request: %w", h.rq, err)
	}

	return nil
}

func (h *ById) Handle(ctx context.Context) (any, error) {
	user, err := h.service.GetByID(ctx, h.rq.Id)
	if err != nil {
		return nil, fmt.Errorf("service.GetByID: %w", err)
	}

	return ByIdResponse{User: user}, nil
}

func ByIdHandler(app *application.App) func() api.Handler {
	st := storage.NewUsers(app.Db)

	return func() api.Handler {
		return &ById{
			service: users.NewService(st),
			rq:      ByIdRequest{},
		}
	}
}
