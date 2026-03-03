package dto

type CreateUserParams struct {
	ID           string
	FirstName    string
	LastName     string
	FullName     string
	Age          int
	IsMarried    bool
	PasswordHash string
}

type UserRecord struct {
	ID           string
	FirstName    string
	LastName     string
	FullName     string
	Age          int
	IsMarried    bool
	PasswordHash string
}

type ProductRecord struct {
	ID          string
	Description string
	Tags        []string
	Quantity    int
	Price       int64
}
