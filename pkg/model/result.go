package model

import "net/http"

type Result struct {
	Code    uint   `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func Success(data any) *Result {
	return &Result{
		Code:    http.StatusOK,
		Message: http.StatusText(http.StatusOK),
		Data:    data,
	}
}

func Failed(msg string) *Result {
	return &Result{
		Code:    http.StatusBadRequest,
		Message: msg,
		Data:    nil,
	}
}

func FailedNotToken(msg string) *Result {
	return &Result{
		Code:    http.StatusUnauthorized,
		Message: msg,
		Data:    nil,
	}
}
