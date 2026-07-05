package apperr

import "errors"

var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
	ErrBadRequest   = errors.New("bad request")
)

const (
	CodeOK              = 0
	CodeBadRequest      = 40001
	CodeUnauthorized    = 40101
	CodeForbidden       = 40301
	CodeNotFound        = 40401
	CodeConflict        = 40901
	CodeInternal        = 50001
)

func HTTPStatus(code int) int {
	switch {
	case code == CodeOK:
		return 200
	case code >= 40001 && code < 40100:
		return 400
	case code >= 40101 && code < 40200:
		return 401
	case code >= 40301 && code < 40400:
		return 403
	case code >= 40401 && code < 40500:
		return 404
	case code >= 40901 && code < 41000:
		return 409
	default:
		return 500
	}
}

func CodeFromError(err error) int {
	switch {
	case errors.Is(err, ErrUnauthorized):
		return CodeUnauthorized
	case errors.Is(err, ErrForbidden):
		return CodeForbidden
	case errors.Is(err, ErrNotFound):
		return CodeNotFound
	case errors.Is(err, ErrConflict):
		return CodeConflict
	case errors.Is(err, ErrBadRequest):
		return CodeBadRequest
	default:
		return CodeInternal
	}
}

func MessageFromError(err error) string {
	switch {
	case errors.Is(err, ErrUnauthorized):
		return "unauthorized"
	case errors.Is(err, ErrForbidden):
		return "forbidden"
	case errors.Is(err, ErrNotFound):
		return "resource not found"
	case errors.Is(err, ErrConflict):
		return "resource conflict"
	case errors.Is(err, ErrBadRequest):
		return "invalid request"
	default:
		return "internal server error"
	}
}
