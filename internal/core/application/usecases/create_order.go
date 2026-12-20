package usecases

import (
	"context"
	"fmt"
	"purchase-order-management-api/internal/core/application/ports"
	"purchase-order-management-api/internal/core/domain"
	"time"
)

type CreateOrderInput struct {
	IdempotencyKey string
	SupplierName   string
	Notes          string
	Items          []CreateOrderItemInput
}

type CreateOrderItemInput struct {
	ProductName string
	Quantity    int
	UnitPrice   float64
}

type CreateOrderUseCase struct {
	repo  ports.OrderRepository
	cache ports.OrderCache
	idGen ports.IDGenerator
}

func NewCreateOrderUseCase(repo ports.OrderRepository, cache ports.OrderCache, idGen ports.IDGenerator) *CreateOrderUseCase {
	return &CreateOrderUseCase{repo: repo, cache: cache, idGen: idGen}
}

func (uc *CreateOrderUseCase) Execute(ctx context.Context, input CreateOrderInput) (*domain.PurchaseOrder, error) {
	// 1. Verificar idempotencia en Redis si el cliente envió la clave
	if input.IdempotencyKey != "" {
		exists, err := uc.cache.CheckAndLockIdempotency(ctx, input.IdempotencyKey, 24*time.Hour)
		if err != nil {
			return nil, fmt.Errorf("idempotency check failed: %w", err)
		}
		if exists {
			return nil, domain.ErrDuplicateIdempotency
		}
	}

	// 2. Mapear ítems y construir entidad de dominio (ejecuta validaciones)
	items := make([]domain.OrderItem, 0, len(input.Items))

	for _, it := range input.Items {
		items = append(items, domain.OrderItem{
			ID:          uc.idGen.NewUUID(),
			ProductName: it.ProductName,
			Quantity:    it.Quantity,
			UnitPrice:   it.UnitPrice,
		})
	}

	order, err := domain.NewPurchaseOrder(
		uc.idGen.NewUUID(),
		uc.idGen.NewOrderNumber(),
		input.SupplierName,
		input.Notes,
		items,
	)

	if err != nil {
		return nil, err
	}

	if err := uc.repo.Save(ctx, order); err != nil {
		return nil, fmt.Errorf("failed to save purchase order: %w", err)
	}

	_ = uc.cache.InvalidateSummary(ctx)

	return order, nil
}
