package service

import (
	"context"
	"errors"
	"net/http"
)

type ErrorPayload struct {
	Code string `json:"code"`
	Message string `json:"message"`
}

type ClientError struct {
	Status int
	Code string
	Message string
}

func (e *ClientError) Error() string {
	return e.Message
}

func ClassifyError(err error) (int, ErrorPayload) {
	if err == nil {
		return http.StatusOK, ErrorPayload{}
	}
	var client *ClientError
	if errors.As(err, &client) {
		return client.Status, ErrorPayload{Code: client.Code, Message: client.Message}
	}
	if errors.Is(err, context.Canceled) {
		return 499, ErrorPayload{Code: "request_cancelled", Message: err.Error()}
	}
	return http.StatusInternalServerError, ErrorPayload{Code: "internal_error", Message: err.Error()}
}

func Invalid(code, message string) error {
	return &ClientError{Status: http.StatusBadRequest, Code: code, Message: message}
}

func Missing(code, message string) error {
	return &ClientError{Status: http.StatusNotFound, Code: code, Message: message}
}
