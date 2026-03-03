package dto

type RegisterUserInput struct {
	FirstName string
	LastName  string
	Age       int
	IsMarried bool
	Password  string
}

type RegisterUserOutput struct {
	ID       string
	FullName string
}

type LoginInput struct {
	Username string
	Password string
}

type TokenOutput struct {
	AccessToken string
	TokenType   string
	ExpiresIn   int
}

type OrderItemInput struct {
	ProductID string
	Quantity  int
}

type CreateOrderInput struct {
	UserID string
	Items  []OrderItemInput
}

type CreateOrderOutput struct {
	OrderID string
}
