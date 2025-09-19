package errors

import (
    "fmt"
)

type AppError struct {
    Type    string `json:"type"`
    Message string `json:"message"`
    Code    int    `json:"code"`
}

func (e AppError) Error() string {
    return e.Message
}

var (
    ErrInvalidCredentials = AppError{
        Type:    "INVALID_CREDENTIALS",
        Message: "Invalid username or password",
        Code:    401,
    }
    
    ErrUserNotFound = AppError{
        Type:    "USER_NOT_FOUND",
        Message: "User not found",
        Code:    404,
    }
    
    ErrUnauthorized = AppError{
        Type:    "UNAUTHORIZED",
        Message: "Unauthorized access",
        Code:    401,
    }
    
    ErrInternalServer = AppError{
        Type:    "INTERNAL_SERVER_ERROR",
        Message: "Internal server error",
        Code:    500,
    }
)

func NewAppError(errType, message string, code int) AppError {
    return AppError{
        Type:    errType,
        Message: message,
        Code:    code,
    }
}

func Wrap(err error, message string) error {
    return fmt.Errorf("%s: %w", message, err)
}