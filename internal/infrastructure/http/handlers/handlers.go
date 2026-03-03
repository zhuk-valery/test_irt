package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	hdto "test_irt/internal/infrastructure/http/dto"
	sdto "test_irt/internal/service/dto"
	"test_irt/pkg/auth"
)

type Authenticator interface {
	Register(ctx context.Context, input sdto.RegisterUserInput) (sdto.RegisterUserOutput, error)
	Token(ctx context.Context, input sdto.LoginInput) (sdto.TokenOutput, error)
}

type OrderCreator interface {
	CreateOrder(ctx context.Context, input sdto.CreateOrderInput) (sdto.CreateOrderOutput, error)
}

type Handler struct {
	auth   Authenticator
	orders OrderCreator
	oauth  *auth.OAuthManager
}

func NewHandler(authS Authenticator, orderS OrderCreator, oauth *auth.OAuthManager) *Handler {
	return &Handler{auth: authS, orders: orderS, oauth: oauth}
}

// Register creates a new user account.
// @Summary Register user
// @Description Creates a new user and returns generated user id with full name.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "Registration payload"
// @Success 201 {object} dto.RegisterUserOutput
// @Failure 400 {string} string "bad request"
// @Router /register [post]
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req hdto.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	res, err := h.auth.Register(r.Context(), sdto.RegisterUserInput(req))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeResponse(w, http.StatusCreated, res)
}

// Token issues an OAuth-like access token by username/password.
// @Summary Get access token
// @Description Issues bearer token for valid user credentials. Supported grant_type: password.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.TokenRequest true "Token request payload"
// @Success 200 {object} dto.TokenOutput
// @Failure 400 {string} string "bad request"
// @Failure 401 {string} string "unauthorized"
// @Router /oauth/token [post]
func (h *Handler) Token(w http.ResponseWriter, r *http.Request) {
	var req hdto.TokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.GrantType != "password" {
		http.Error(w, "unsupported grant_type", http.StatusBadRequest)
		return
	}

	res, err := h.auth.Token(r.Context(), sdto.LoginInput{Username: req.Username, Password: req.Password})
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	writeResponse(w, http.StatusOK, res)
}

// CreateOrder creates a new order for an authenticated user.
// @Summary Create order
// @Description Creates order with provided items for current authenticated user.
// @Tags orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateOrderRequest true "Order payload"
// @Success 201 {object} dto.CreateOrderOutput
// @Failure 400 {string} string "bad request"
// @Failure 401 {string} string "unauthorized"
// @Router /orders [post]
func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(string)
	if !ok || userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req hdto.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	items := make([]sdto.OrderItemInput, 0, len(req.Items))
	for _, i := range req.Items {
		items = append(items, sdto.OrderItemInput{ProductID: i.ProductID, Quantity: i.Quantity})
	}

	res, err := h.orders.CreateOrder(r.Context(), sdto.CreateOrderInput{UserID: userID, Items: items})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeResponse(w, http.StatusCreated, res)
}

func (h *Handler) AuthMiddleware(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hdr := r.Header.Get("Authorization")
		if !strings.HasPrefix(hdr, "Bearer ") {
			http.Error(w, "missing bearer token", http.StatusUnauthorized)
			return
		}

		token := strings.TrimPrefix(hdr, "Bearer ")
		uid, err := h.oauth.ParseToken(token)
		if err != nil {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), "userID", uid)
		handler.ServeHTTP(w, r.WithContext(ctx))
	})
}

func writeResponse(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(payload)
}
