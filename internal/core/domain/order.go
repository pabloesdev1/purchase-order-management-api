package domain

import (
	"fmt"
	"strings"
	"time"
)

type OrderStatus string

const (
	StatusDraft           OrderStatus = "DRAFT"
	StatusPendingApproval OrderStatus = "PENDING_APPROVAL"
	StatusApproved        OrderStatus = "APPROVED"
	StatusRejected        OrderStatus = "REJECTED"
)

type OrderItem struct {
	ID          string
	ProductName string
	Quantity    int
	UnitPrice   float64
	Subtotal    float64
}

type PurchaseOrder struct {
	ID           string
	OrderNumber  string
	SupplierName string
	Status       OrderStatus
	TotalAmount  float64
	Notes        string
	Items        []OrderItem
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func NewPurchaseOrder(id, orderNumber, supplierName, notes string, items []OrderItem) (*PurchaseOrder, error) {
	supplierName = strings.TrimSpace(supplierName)

	if supplierName == "" {
		return nil, ErrEmptySupplier
	}

	if len(items) == 0 {
		return nil, ErrEmptyOrderItems
	}

	var total float64
	validatedItems := make([]OrderItem, 0, len(items))

	for _, item := range items {
		if strings.TrimSpace(item.ProductName) == "" || item.Quantity <= 0 {
			return nil, ErrInvalidItemQuantity
		}

		if item.UnitPrice < 0 {
			return nil, ErrInvalidItemPrice
		}

		item.Subtotal = float64(item.Quantity) * item.UnitPrice
		total += item.Subtotal
		validatedItems = append(validatedItems, item)
	}

	now := time.Now().UTC()
	return &PurchaseOrder{
		ID:           id,
		OrderNumber:  orderNumber,
		SupplierName: supplierName,
		Status:       StatusPendingApproval,
		TotalAmount:  total,
		Notes:        strings.TrimSpace(notes),
		Items:        validatedItems,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil

}

func (o *PurchaseOrder) Approve() error {
	if o.Status != StatusPendingApproval {
		return fmt.Errorf("%w: cannot approve order in status %s", ErrInvalidStatusChange, o.Status)
	}

	o.Status = StatusApproved
	o.UpdatedAt = time.Now().UTC()
	return nil
}

func (o *PurchaseOrder) Reject(reason string) error {
	if o.Status != StatusPendingApproval {
		return fmt.Errorf("%w: cannot reject order in status %s", ErrInvalidStatusChange, o.Status)
	}

	o.Status = StatusRejected
	if strings.TrimSpace(reason) != "" {
		o.Notes = fmt.Sprintf("%s | Rejected: %s", o.Notes, strings.TrimSpace(reason))
	}

	o.UpdatedAt = time.Now().UTC()
	return nil
}
