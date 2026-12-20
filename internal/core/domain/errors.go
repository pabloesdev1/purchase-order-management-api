package domain

import (
	"errors"
)

var (
	ErrOrderNotFound        = errors.New("purchase order not found")
	ErrEmptySupplier        = errors.New("supplier name is required")
	ErrEmptyOrderItems      = errors.New("purchase order must have at least one item")
	ErrInvalidItemQuantity  = errors.New("item quantity must be greater than zero")
	ErrInvalidItemPrice     = errors.New("item unit price cannot be negative")
	ErrInvalidStatusChange  = errors.New("invalid order status transition")
	ErrDuplicateIdempotency = errors.New("duplicate request detected by idempotency key")
)
