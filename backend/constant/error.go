package constant

import (
	"fmt"
	"net/http"
	"strings"
)

type Error struct {
	Status  int
	Code    string
	Message string
	Fields  map[string]any
}

func (e *Error) Error() string {
	if e.Message == "" {
		return e.Code
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *Error) Wrap(fields map[string]any) *Error {
	merged := make(map[string]any, len(e.Fields)+len(fields))
	for key, value := range e.Fields {
		merged[key] = value
	}
	for key, value := range fields {
		merged[key] = value
	}

	return &Error{Status: e.Status, Code: e.Code, Message: e.Message, Fields: merged}
}

func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func BadRequest(code, message string) *Error {
	return New(http.StatusBadRequest, code, message)
}

func Validation(fields map[string]any) *Error {
	return &Error{
		Status:  http.StatusBadRequest,
		Code:    CodeValidation,
		Message: "request validation failed",
		Fields:  fields,
	}
}

func NotFound(code, message string) *Error {
	return New(http.StatusNotFound, code, message)
}

func Conflict(code, message string) *Error {
	return New(http.StatusConflict, code, message)
}

func Internal(message string) *Error {
	if message == "" {
		message = "internal server error"
	}
	return New(http.StatusInternalServerError, CodeInternal, message)
}

var (
	ErrProductNotFound   = fmt.Errorf("product not found")
	ErrProductHasHistory = fmt.Errorf("product has movement or order history")
	ErrOrderNotFound     = fmt.Errorf("order not found")
	ErrOrderCancelled    = fmt.Errorf("order already cancelled")
)

type ErrDuplicateSKU struct {
	SKU string
}

func (e ErrDuplicateSKU) Error() string { return "sku already exists: " + e.SKU }

type ErrUnknownSKU struct {
	SKUs []string
}

func (e ErrUnknownSKU) Error() string { return "unknown sku: " + strings.Join(e.SKUs, ", ") }

type ErrInsufficientStock struct {
	SKU       string
	Available int
}

func (e ErrInsufficientStock) Error() string {
	if e.SKU == "" {
		return fmt.Sprintf("insufficient stock, available: %d", e.Available)
	}
	return fmt.Sprintf("insufficient stock for sku %s, available: %d", e.SKU, e.Available)
}
