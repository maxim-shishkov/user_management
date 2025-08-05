package api

import "user_management/exceptions"

const (
	StatusOk  = "ok"
	StatusErr = "error"
)

type Response struct {
	Status string            `json:"status"`
	Data   any               `json:"data,omitempty"`
	Error  *exceptions.Error `json:"error,omitempty"`
}

func Ok(data any) Response {
	return Response{
		Status: StatusOk,
		Data:   data,
		Error:  nil,
	}
}

func Err(err *exceptions.Error) Response {
	return Response{
		Status: StatusErr,
		Data:   nil,
		Error:  err,
	}
}
