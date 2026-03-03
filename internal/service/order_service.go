package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"test_irt/internal/domain"
	"test_irt/internal/service/dto"
	"test_irt/internal/validator"
)

type OrderService struct {
	products ProductManager
	orders   OrderCreator
	txMgr    TransactionManager
}

func NewOrderService(products ProductManager, orders OrderCreator, txMgr TransactionManager) *OrderService {
	return &OrderService{products: products, orders: orders, txMgr: txMgr}
}

func (s *OrderService) CreateOrder(ctx context.Context, input dto.CreateOrderInput) (dto.CreateOrderOutput, error) {
	orderMap := OrderInputToMap(input)
	if err := validator.ValidateOrderRequest(orderMap); err != nil {
		return dto.CreateOrderOutput{}, fmt.Errorf("validate order: %w", err)
	}

	tx, err := s.txMgr.Begin(ctx)
	if err != nil {
		return dto.CreateOrderOutput{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	ids := make([]string, 0, len(orderMap))
	for productID := range orderMap {
		ids = append(ids, productID)
	}

	products, err := s.products.GetByIDsForUpdate(ctx, tx, ids)
	if err != nil {
		return dto.CreateOrderOutput{}, fmt.Errorf("get products: %w", err)
	}

	productsByID := map[string]domain.Product{}
	for _, p := range products {
		productsByID[p.ID] = p
	}

	order := domain.Order{ID: uuid.NewString(), UserID: input.UserID, Items: make([]domain.OrderItem, 0, len(orderMap))}
	for productID, requestedQty := range orderMap {
		prod, ok := productsByID[productID]
		if !ok {
			return dto.CreateOrderOutput{}, fmt.Errorf("product %s not found", productID)
		}

		if prod.Quantity < requestedQty {
			return dto.CreateOrderOutput{}, fmt.Errorf("%w: %s", ErrOutOfStock, productID)
		}

		newQty := prod.Quantity - requestedQty
		if err := s.products.UpdateQuantity(ctx, tx, productID, newQty); err != nil {
			return dto.CreateOrderOutput{}, fmt.Errorf("update product quantity: %w", err)
		}

		order.Items = append(order.Items, domain.OrderItem{ProductID: productID, Description: prod.Description, Quantity: requestedQty, PriceAtOrder: prod.Price})
	}

	if err := s.orders.CreateOrder(ctx, tx, order); err != nil {
		return dto.CreateOrderOutput{}, fmt.Errorf("create order: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return dto.CreateOrderOutput{}, fmt.Errorf("commit transaction: %w", err)
	}

	return dto.CreateOrderOutput{OrderID: order.ID}, nil
}

func OrderInputToMap(input dto.CreateOrderInput) map[string]int {
	out := make(map[string]int, len(input.Items))
	for _, item := range input.Items {
		out[item.ProductID] += item.Quantity
	}
	return out
}
