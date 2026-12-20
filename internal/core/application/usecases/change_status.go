package usecases

import (
	"context"
	"fmt"
	"purchase-order-management-api/internal/core/application/ports"
	"purchase-order-management-api/internal/core/domain"
)

type ChangeOrderStatusUseCase struct {
	repo  ports.OrderRepository
	cache ports.OrderCache
}

func NewChangeOrderStatusUseCase(repo ports.OrderRepository, cache ports.OrderCache) *ChangeOrderStatusUseCase {
	return &ChangeOrderStatusUseCase{repo: repo, cache: cache}
}

func (uc *ChangeOrderStatusUseCase) Approve(ctx context.Context, orderID string) (*domain.PurchaseOrder, error) {
	order, err := uc.repo.FindByID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	if err := order.Approve(); err != nil {
		return nil, err
	}

	if err := uc.repo.Update(ctx, order); err != nil {
		return nil, fmt.Errorf("failed to update approved order: %w", err)
	}

	_ = uc.cache.InvalidateSummary(ctx)
	return order, nil
}

func (uc *ChangeOrderStatusUseCase) Reject(ctx context.Context, orderID, reason string) (*domain.PurchaseOrder, error) {
	order, err := uc.repo.FindByID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	if err := order.Reject(reason); err != nil {
		return nil, err
	}

	if err := uc.repo.Update(ctx, order); err != nil {
		return nil, fmt.Errorf("failed to update rejected order: %w", err)
	}

	_ = uc.cache.InvalidateSummary(ctx)
	return order, nil
}
