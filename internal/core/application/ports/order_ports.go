package ports

import (
	"context"
	"purchase-order-management-api/internal/core/domain"
	"time"
)

type OrderSummary struct {
	TotalOrders   int     `json:"total_orders"`
	PendingCount  int     `json:"pending_count"`
	ApprovedCount int     `json:"approved_count"`
	RejectedCount int     `json:"rejected_count"`
	TotalSpent    float64 `json:"total_spent"`
}

type OrderRepository interface {
	Save(ctx context.Context, order *domain.PurchaseOrder) error
	FindByID(ctx context.Context, id string) (*domain.PurchaseOrder, error)
	List(ctx context.Context, status string, limit, offset int) ([]*domain.PurchaseOrder, error)
	Update(ctx context.Context, order *domain.PurchaseOrder) error
	GetSummary(ctx context.Context) (*OrderSummary, error)
}

type OrderCache interface {
	// CheckAndLockIdempotency devuelve true si la clave ya fue procesada
	CheckAndLockIdempotency(ctx context.Context, key string, ttl time.Duration) (bool, error)
	GetSummary(ctx context.Context) (*OrderSummary, error)
	SetSummary(ctx context.Context, summary *OrderSummary, ttl time.Duration) error
	InvalidateSummary(ctx context.Context) error
}

// IDGenerator abstrae la generación de UUIDs y números de orden para facilitar tests
type IDGenerator interface {
	NewUUID() string
	NewOrderNumber() string
}
