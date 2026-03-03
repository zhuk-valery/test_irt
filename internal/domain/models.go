package domain

import "time"

type User struct {
	ID           string
	FirstName    string
	LastName     string
	FullName     string
	Age          int
	IsMarried    bool
	PasswordHash string
	CreatedAt    time.Time
}

type Product struct {
	ID          string
	Description string
	Tags        []string
	Quantity    int
	Price       int64
	CreatedAt   time.Time
}

type Order struct {
	ID        string
	UserID    string
	Items     []OrderItem
	CreatedAt time.Time
}

type OrderItem struct {
	ProductID    string
	Description  string
	Quantity     int
	PriceAtOrder int64
}
