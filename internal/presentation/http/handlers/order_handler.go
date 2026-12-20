package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"purchase-order-management-api/internal/core/application/ports"
	"purchase-order-management-api/internal/core/application/usecases"
	"purchase-order-management-api/internal/core/domain"
	"purchase-order-management-api/internal/presentation/http/dtos"

	"github.com/go-chi/chi/v5"
)

type OrderHandler struct {
	createUC *usecases.CreateOrderUseCase
	statusUC *usecases.ChangeOrderStatusUseCase
	repo     ports.OrderRepository
	cache    ports.OrderCache
}

func NewOrderHandler(
	createUC *usecases.CreateOrderUseCase,
	statusUC *usecases.ChangeOrderStatusUseCase,
	repo ports.OrderRepository,
	cache ports.OrderCache,
) *OrderHandler {
	return &OrderHandler{
		createUC: createUC,
		statusUC: statusUC,
		repo:     repo,
		cache:    cache,
	}
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dtos.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body"})
		return
	}

	items := make([]usecases.CreateOrderItemInput, 0, len(req.Items))
	for _, it := range req.Items {
		items = append(items, usecases.CreateOrderItemInput{
			ProductName: it.ProductName,
			Quantity:    it.Quantity,
			UnitPrice:   it.UnitPrice,
		})
	}

	input := usecases.CreateOrderInput{
		IdempotencyKey: r.Header.Get("Idempotency-Key"),
		SupplierName:   req.SupplierName,
		Notes:          req.Notes,
		Items:          items,
	}

	order, err := h.createUC.Execute(r.Context(), input)
	if err != nil {
		handleDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, dtos.ToOrderResponse(order))
}

func (h *OrderHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	order, err := h.repo.FindByID(r.Context(), id)
	if err != nil {
		handleDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dtos.ToOrderResponse(order))
}

func (h *OrderHandler) List(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	orders, err := h.repo.List(r.Context(), status, limit, offset)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list orders"})
		return
	}

	resp := make([]dtos.OrderResponse, 0, len(orders))
	for _, o := range orders {
		resp = append(resp, dtos.ToOrderResponse(o))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *OrderHandler) Approve(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	order, err := h.statusUC.Approve(r.Context(), id)
	if err != nil {
		handleDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dtos.ToOrderResponse(order))
}

func (h *OrderHandler) Reject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req dtos.RejectOrderRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	order, err := h.statusUC.Reject(r.Context(), id, req.Reason)
	if err != nil {
		handleDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dtos.ToOrderResponse(order))
}

func (h *OrderHandler) Summary(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// 1. Intentar leer desde caché en Redis
	if cached, err := h.cache.GetSummary(ctx); err == nil && cached != nil {
		w.Header().Set("X-Cache", "HIT")
		writeJSON(w, http.StatusOK, cached)
		return
	}

	// 2. Si no está en caché, consultar Postgres y guardar en Redis
	summary, err := h.repo.GetSummary(ctx)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to get summary"})
		return
	}

	_ = h.cache.SetSummary(ctx, summary, 5*time.Minute)
	w.Header().Set("X-Cache", "MISS")
	writeJSON(w, http.StatusOK, summary)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func handleDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrOrderNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, domain.ErrDuplicateIdempotency):
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	case errors.Is(err, domain.ErrInvalidStatusChange):
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
	case errors.Is(err, domain.ErrEmptySupplier),
		errors.Is(err, domain.ErrEmptyOrderItems),
		errors.Is(err, domain.ErrInvalidItemQuantity),
		errors.Is(err, domain.ErrInvalidItemPrice):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	default:
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}
}
