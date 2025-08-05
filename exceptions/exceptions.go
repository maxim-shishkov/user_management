package exceptions

const (
	CodeAccessDenied   = "ACCESS_DENIED"
	CodeNotFound       = "NOT_FOUND"
	CodeInternalError  = "INTERNAL_ERROR"
	CodeInvalidRequest = "INVALID_REQUEST"
)

type Error struct {
	Code string      `json:"code"`
	Msg  string      `json:"msg"`
	Err  string      `json:"err"`
	Data interface{} `json:"data"`
}

func (e *Error) Error() string {
	return e.Msg
}

func AccessDenied(msg string, err error) *Error {
	return &Error{
		Code: CodeAccessDenied,
		Msg:  msg,
		Err:  err.Error(),
		Data: nil,
	}
}

func NotFound(msg string, err error) *Error {
	return &Error{
		Code: CodeNotFound,
		Msg:  msg,
		Err:  err.Error(),
		Data: nil,
	}
}

func InternalError(msg string, err error) *Error {
	return &Error{
		Code: CodeInternalError,
		Msg:  msg,
		Err:  err.Error(),
		Data: nil,
	}
}

func InvalidRequest(msg string, err error) *Error {
	return &Error{
		Code: CodeInvalidRequest,
		Msg:  msg,
		Err:  err.Error(),
		Data: nil,
	}
}
