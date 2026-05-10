package AppErr

import "net/http"

type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"status"`
}

func (e *AppError) Error() string {
	return e.Message
}

var (
	InvalidRequest = &AppError{
		Code:    "INVALID_REQUEST",
		Message: "Invalid input data",
		Status:  http.StatusBadRequest,
	}
	EmailExists = &AppError{
		Code:    "EMAIL_EXISTS",
		Message: "Email already exists",
		Status:  http.StatusConflict,
	}
	Internal = &AppError{
		Code:    "INTERNAL_ERROR",
		Message: "Internal error",
		Status:  http.StatusInternalServerError,
	}
	LoginFailed = &AppError{
		Code:    "LOGIN_FAILED",
		Message: "Login failed",
		Status:  http.StatusNotFound,
	}
	UserNotFound = &AppError{
		Code:    "USER_NOT_FOUND",
		Message: "User not found",
		Status:  http.StatusNotFound,
	}
	InvalidPass = &AppError{
		Code:    "INVALID_PASSWORD",
		Message: "Password is incorrect",
		Status:  http.StatusUnauthorized,
	}
	MissingAuthHeader = &AppError{
		Code:    "MISSING_AUTH_HEADER",
		Message: "Authorization header is required",
		Status:  http.StatusUnauthorized,
	}
	InvalidToken = &AppError{
		Code:    "INVALID_TOKEN",
		Message: "Invalid or expired token",
		Status:  http.StatusUnauthorized,
	}
)
