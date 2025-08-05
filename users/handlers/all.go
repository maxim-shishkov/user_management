package handlers

import (
	"context"
	"fmt"

	"user_management/application"
	"user_management/server/api"
	"user_management/users"
	"user_management/users/storage"
)

type AllRequest struct{}

type All struct {
	service *users.Service
	rq      AllRequest
}
type AllResponse struct {
	Users []users.User `json:"users"`
}

func (h *All) InitRequest(init func(any) error) error {
	if err := init(&h.rq); err != nil {
		return fmt.Errorf("can't init %T request: %w", h.rq, err)
	}

	return nil
}

func (h *All) Handle(ctx context.Context) (any, error) {
	us, err := h.service.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("service.List: %w", err)
	}

	return AllResponse{Users: us}, nil
}

func AllHandler(app *application.App) func() api.Handler {
	st := storage.NewUsers(app.Db)

	return func() api.Handler {
		return &All{
			service: users.NewService(st),
			rq:      AllRequest{},
		}
	}
}
