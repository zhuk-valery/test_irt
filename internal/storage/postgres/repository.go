package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"test_irt/internal/domain"
	"test_irt/internal/service"
	"test_irt/internal/storage/postgres/dto"
)

type Store struct {
	pool *pgxpool.Pool
}

type Tx struct {
	tx pgx.Tx
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Begin(ctx context.Context) (service.Tx, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	return &Tx{tx: tx}, nil
}

func (t *Tx) Commit(ctx context.Context) error {
	return t.tx.Commit(ctx)
}

func (t *Tx) Rollback(ctx context.Context) error {
	return t.tx.Rollback(ctx)
}

func unwrap(tx service.Tx) (pgx.Tx, error) {
	pgTx, ok := tx.(*Tx)
	if !ok {
		return nil, errors.New("invalid tx type")
	}
	return pgTx.tx, nil
}

func (s *Store) CreateUser(ctx context.Context, user domain.User) error {
	p := UserToCreateParams(user)
	_, err := s.pool.Exec(ctx, `INSERT INTO users(id, firstname, lastname, fullname, age, is_married, password_hash)
VALUES($1,$2,$3,$4,$5,$6,$7)`, p.ID, p.FirstName, p.LastName, p.FullName, p.Age, p.IsMarried, p.PasswordHash)
	return err
}

func (s *Store) GetByFullName(ctx context.Context, fullName string) (domain.User, error) {
	var rec dto.UserRecord
	err := s.pool.QueryRow(ctx, `SELECT id, firstname, lastname, fullname, age, is_married, password_hash FROM users WHERE fullname=$1`, fullName).
		Scan(&rec.ID, &rec.FirstName, &rec.LastName, &rec.FullName, &rec.Age, &rec.IsMarried, &rec.PasswordHash)
	if err != nil {
		return domain.User{}, err
	}
	return UserRecordToDomain(rec), nil
}

func (s *Store) GetByID(ctx context.Context, id string) (domain.User, error) {
	var rec dto.UserRecord
	err := s.pool.QueryRow(ctx, `SELECT id, firstname, lastname, fullname, age, is_married, password_hash FROM users WHERE id=$1`, id).
		Scan(&rec.ID, &rec.FirstName, &rec.LastName, &rec.FullName, &rec.Age, &rec.IsMarried, &rec.PasswordHash)
	if err != nil {
		return domain.User{}, err
	}
	return UserRecordToDomain(rec), nil
}

func (s *Store) GetByIDsForUpdate(ctx context.Context, tx service.Tx, ids []string) ([]domain.Product, error) {
	pgxTx, err := unwrap(tx)
	if err != nil {
		return nil, fmt.Errorf("unwrap transaction: %w", err)
	}

	rows, err := pgxTx.Query(ctx, `SELECT id, description, tags, quantity, price FROM products WHERE id = ANY($1) FOR UPDATE`, ids)
	if err != nil {
		return nil, fmt.Errorf("query products: %w", err)
	}
	defer rows.Close()

	result := make([]domain.Product, 0, len(ids))
	for rows.Next() {
		var rec dto.ProductRecord
		if err := rows.Scan(&rec.ID, &rec.Description, &rec.Tags, &rec.Quantity, &rec.Price); err != nil {
			return nil, fmt.Errorf("scan product row: %w", err)
		}
		result = append(result, ProductRecordToDomain(rec))
	}

	return result, rows.Err()
}

func (s *Store) UpdateQuantity(ctx context.Context, tx service.Tx, productID string, quantity int) error {
	pgxTx, err := unwrap(tx)
	if err != nil {
		return fmt.Errorf("unwrap transaction: %w", err)
	}

	_, err = pgxTx.Exec(ctx, `UPDATE products SET quantity=$2 WHERE id=$1`, productID, quantity)
	return err
}

func (s *Store) CreateOrder(ctx context.Context, tx service.Tx, order domain.Order) error {
	pgxTx, err := unwrap(tx)
	if err != nil {
		return fmt.Errorf("unwrap transaction: %w", err)
	}

	_, err = pgxTx.Exec(ctx, `INSERT INTO orders(id, user_id) VALUES($1,$2)`, order.ID, order.UserID)
	if err != nil {
		return fmt.Errorf("insert order: %w", err)
	}

	for _, item := range order.Items {
		_, err = pgxTx.Exec(ctx, `INSERT INTO order_items(order_id, product_id, description, quantity, price_at_order)
VALUES($1,$2,$3,$4,$5)`, order.ID, item.ProductID, item.Description, item.Quantity, item.PriceAtOrder)
		if err != nil {
			return fmt.Errorf("insert order item: %w", err)
		}
	}

	return nil
}

func UserToCreateParams(u domain.User) dto.CreateUserParams {
	return dto.CreateUserParams{
		ID:           u.ID,
		FirstName:    u.FirstName,
		LastName:     u.LastName,
		FullName:     u.FullName,
		Age:          u.Age,
		IsMarried:    u.IsMarried,
		PasswordHash: u.PasswordHash,
	}
}

func UserRecordToDomain(u dto.UserRecord) domain.User {
	return domain.User{
		ID:           u.ID,
		FirstName:    u.FirstName,
		LastName:     u.LastName,
		FullName:     u.FullName,
		Age:          u.Age,
		IsMarried:    u.IsMarried,
		PasswordHash: u.PasswordHash,
	}
}

func ProductRecordToDomain(p dto.ProductRecord) domain.Product {
	return domain.Product{
		ID:          p.ID,
		Description: p.Description,
		Tags:        p.Tags,
		Quantity:    p.Quantity,
		Price:       p.Price,
	}
}
