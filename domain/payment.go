package domain

import (
	"context"
	"time"
)

type GatewayType string

const (
	GatewayFlow        GatewayType = "flow"
	GatewayMercadoPago GatewayType = "mercadopago"
	GatewayTransbank   GatewayType = "transbank"
)

type PaymentStatus string

const (
	StatusPending  PaymentStatus = "pending"
	StatusApproved PaymentStatus = "approved"
	StatusRejected PaymentStatus = "rejected"
)

type Payment struct {
	ID               string        `json:"id"`
	Amount           float64       `json:"amount"`
	Currency         string        `json:"currency"`
	Status           PaymentStatus `json:"status"`
	Gateway          GatewayType   `json:"gateway"`
	GatewayReference string        `json:"gateway_reference"`
	PaymentURL       string        `json:"payment_url,omitempty"`
	CreatedAt        time.Time     `json:"created_at"`
}

type PaymentResult struct {
	GatewayReference string
	PaymentURL       string
	Status           PaymentStatus
}

// PaymentGateway is the driven port for external payment providers
type PaymentGateway interface {
	CreatePayment(ctx context.Context, p *Payment) (*PaymentResult, error)
	ConfirmPayment(ctx context.Context, params map[string]string) (*PaymentResult, error)
}

// PaymentRepository is the driven port for database storage
type PaymentRepository interface {
	Save(ctx context.Context, p *Payment) error
	GetByID(ctx context.Context, id string) (*Payment, error)
	Update(ctx context.Context, p *Payment) error
}

// PaymentUseCase is the driving port for business logic
type PaymentUseCase interface {
	InitiatePayment(ctx context.Context, amount float64, currency string, gateway GatewayType) (*Payment, error)
	ConfirmPayment(ctx context.Context, gateway GatewayType, params map[string]string) (*Payment, error)
	GetPayment(ctx context.Context, id string) (*Payment, error)
}
