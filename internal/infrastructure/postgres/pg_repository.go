package postgres

import (
	"context"
	"errors"
	"fmt"

	"purchase-order-management-api/internal/core/application/ports"
	"purchase-order-management-api/internal/core/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OrderRepository struct {
	pool *pgxpool.Pool
}

func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{pool: pool}
}

func (r *OrderRepository) Save(ctx context.Context, order *domain.PurchaseOrder) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	queryOrder := `
		INSERT INTO purchase_orders (id, order_number, supplier_name, status, total_amount, notes, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err = tx.Exec(ctx, queryOrder,
		order.ID, order.OrderNumber, order.SupplierName, string(order.Status),
		order.TotalAmount, order.Notes, order.CreatedAt, order.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert purchase_order: %w", err)
	}

	queryItem := `
		INSERT INTO purchase_order_items (id, order_id, product_name, quantity, unit_price, subtotal)
		VALUES ($1, $2, $3, $4, $5, $6)`

	for _, item := range order.Items {
		_, err = tx.Exec(ctx, queryItem,
			item.ID, order.ID, item.ProductName, item.Quantity, item.UnitPrice, item.Subtotal,
		)
		if err != nil {
			return fmt.Errorf("insert purchase_order_item: %w", err)
		}
	}

	return tx.Commit(ctx)
}

func (r *OrderRepository) FindByID(ctx context.Context, id string) (*domain.PurchaseOrder, error) {
	queryOrder := `
		SELECT id, order_number, supplier_name, status, total_amount, notes, created_at, updated_at
		FROM purchase_orders WHERE id = $1`

	var o domain.PurchaseOrder
	var statusStr string
	err := r.pool.QueryRow(ctx, queryOrder, id).Scan(
		&o.ID, &o.OrderNumber, &o.SupplierName, &statusStr,
		&o.TotalAmount, &o.Notes, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrOrderNotFound
		}
		return nil, fmt.Errorf("query order: %w", err)
	}
	o.Status = domain.OrderStatus(statusStr)

	rows, err := r.pool.Query(ctx, `
		SELECT id, product_name, quantity, unit_price, subtotal
		FROM purchase_order_items WHERE order_id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("query order items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var it domain.OrderItem
		if err := rows.Scan(&it.ID, &it.ProductName, &it.Quantity, &it.UnitPrice, &it.Subtotal); err != nil {
			return nil, fmt.Errorf("scan item: %w", err)
		}
		o.Items = append(o.Items, it)
	}

	return &o, nil
}

func (r *OrderRepository) List(ctx context.Context, status string, limit, offset int) ([]*domain.PurchaseOrder, error) {
	query := `
		SELECT id, order_number, supplier_name, status, total_amount, notes, created_at, updated_at
		FROM purchase_orders
		WHERE ($1 = '' OR status = $1)
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, query, status, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()

	var orders []*domain.PurchaseOrder
	for rows.Next() {
		var o domain.PurchaseOrder
		var statusStr string
		if err := rows.Scan(&o.ID, &o.OrderNumber, &o.SupplierName, &statusStr, &o.TotalAmount, &o.Notes, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		o.Status = domain.OrderStatus(statusStr)
		orders = append(orders, &o)
	}
	return orders, nil
}

func (r *OrderRepository) Update(ctx context.Context, order *domain.PurchaseOrder) error {
	res, err := r.pool.Exec(ctx, `
		UPDATE purchase_orders SET status = $1, notes = $2, updated_at = $3 WHERE id = $4`,
		string(order.Status), order.Notes, order.UpdatedAt, order.ID,
	)
	if err != nil {
		return fmt.Errorf("update order: %w", err)
	}
	if res.RowsAffected() == 0 {
		return domain.ErrOrderNotFound
	}
	return nil
}

func (r *OrderRepository) GetSummary(ctx context.Context) (*ports.OrderSummary, error) {
	query := `
		SELECT
			COUNT(*) AS total_orders,
			COUNT(*) FILTER (WHERE status = 'PENDING_APPROVAL') AS pending_count,
			COUNT(*) FILTER (WHERE status = 'APPROVED') AS approved_count,
			COUNT(*) FILTER (WHERE status = 'REJECTED') AS rejected_count,
			COALESCE(SUM(total_amount) FILTER (WHERE status = 'APPROVED'), 0) AS total_spent
		FROM purchase_orders`

	var s ports.OrderSummary
	err := r.pool.QueryRow(ctx, query).Scan(
		&s.TotalOrders, &s.PendingCount, &s.ApprovedCount, &s.RejectedCount, &s.TotalSpent,
	)
	if err != nil {
		return nil, fmt.Errorf("get summary: %w", err)
	}
	return &s, nil
}
