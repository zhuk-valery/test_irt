package service

import (
	"context"
	"errors"

	"test_irt/internal/domain"
)

var (
	ErrUnauthorized = errors.New("invalid credentials")
	ErrOutOfStock   = errors.New("product out of stock")
)

//go:generate go run github.com/vektra/mockery/v2@v2.53.3 --name UserManager --dir . --output mocks --outpkg mocks --filename user_manager.go
type UserManager interface {
	CreateUser(ctx context.Context, user domain.User) error
	GetByFullName(ctx context.Context, fullName string) (domain.User, error)
	GetByID(ctx context.Context, id string) (domain.User, error)
}

type ProductManager interface {
	GetByIDsForUpdate(ctx context.Context, tx Tx, ids []string) ([]domain.Product, error)
	UpdateQuantity(ctx context.Context, tx Tx, productID string, quantity int) error
}

type OrderCreator interface {
	CreateOrder(ctx context.Context, tx Tx, order domain.Order) error
}

type Tx interface {
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

type TransactionManager interface {
	Begin(ctx context.Context) (Tx, error)
}
