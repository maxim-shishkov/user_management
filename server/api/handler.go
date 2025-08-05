package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	"user_management/exceptions"
)

type Handler interface {
	InitRequest(init func(rq any) error) error
	Handle(ctx context.Context) (any, error)
}

func (s *Service) Wrap(fn func() Handler, authRequired bool) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		defer func() {
			if r := recover(); r != nil {
				s.writeResponse(writer, errResponse(exceptions.InternalError("internal server error", fmt.Errorf("unexpected panic: %v", r))))
			}
		}()

		h := fn()
		parseAndValidate := func(rq any) error {
			if err := render.DecodeJSON(request.Body, rq); err != nil {
				return exceptions.InvalidRequest("bad request", fmt.Errorf("render.DecodeJSON: %w", err))
			}

			validate := validator.New(validator.WithRequiredStructEnabled())
			if err := validate.Struct(rq); err != nil {
				return exceptions.InvalidRequest("bad request", fmt.Errorf("validate.Struct: %w", err))
			}

			return nil
		}
		if err := h.InitRequest(parseAndValidate); err != nil {
			s.writeResponse(writer, errResponse(err))
			return
		}

		if authRequired {
			t := strings.Split(request.Header.Get("Authorization"), "Bearer ")
			if len(t) < 2 {
				s.writeResponse(writer, errResponse(exceptions.InvalidRequest("Wrong Authorization header", errors.New("bad authorization header"))))
				return
			}

			secretKey, err := s.ParseToken(t[1])
			if err != nil {
				s.writeResponse(writer, errResponse(err))
				return
			}

			if secretKey != s.secretKey {
				s.writeResponse(writer, errResponse(exceptions.AccessDenied("Invalid Authorization token", err)))
				return
			}
		}

		result, err := h.Handle(request.Context())
		if err != nil {
			s.writeResponse(writer, errResponse(err))
			return
		}

		s.writeResponse(writer, Ok(result))
	}
}

func errResponse(err error) Response {
	var exc *exceptions.Error
	if !errors.As(err, &exc) {
		exc = exceptions.InternalError("internal server error", fmt.Errorf("unexpected error: %w", err))
	}

	return Err(exc)
}

func (s *Service) writeResponse(writer http.ResponseWriter, response Response) {
	httpStatusCode := http.StatusOK
	if response.Error != nil {
		switch response.Error.Code {
		case exceptions.CodeInvalidRequest:
			httpStatusCode = http.StatusBadRequest
		case exceptions.CodeInternalError:
			httpStatusCode = http.StatusInternalServerError
		case exceptions.CodeNotFound:
			httpStatusCode = http.StatusNotFound
		case exceptions.CodeAccessDenied:
			httpStatusCode = http.StatusUnauthorized
		}
	}

	if response.Error != nil {
		s.logger.Error(response.Error.Msg, zap.String("error", response.Error.Err))
	}

	if !s.isDev {
		response.Error = nil
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(httpStatusCode)
	b, _ := json.Marshal(response)
	writer.Write(b)
}
