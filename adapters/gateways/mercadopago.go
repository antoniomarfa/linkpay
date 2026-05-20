package gateways

import (
	"context"
	"errors"
	"fmt"

	"linkpay/domain"
)

type MercadoPagoAdapter struct {
	accessToken string
}

func NewMercadoPagoAdapter(accessToken string) *MercadoPagoAdapter {
	return &MercadoPagoAdapter{
		accessToken: accessToken,
	}
}

func (a *MercadoPagoAdapter) CreatePayment(ctx context.Context, p *domain.Payment) (*domain.PaymentResult, error) {
	// Mercado Pago typically creates a preference and returns an init_point URL
	fmt.Printf("[MercadoPagoAdapter] Creating payment preference for amount %.2f\n", p.Amount)

	preferenceID := fmt.Sprintf("mp_pref_%s", p.ID)
	initPoint := fmt.Sprintf("https://www.mercadopago.cl/sandbox/checkout/start?pref_id=%s", preferenceID)

	return &domain.PaymentResult{
		GatewayReference: preferenceID,
		PaymentURL:       initPoint,
		Status:           domain.StatusPending,
	}, nil
}

func (a *MercadoPagoAdapter) ConfirmPayment(ctx context.Context, params map[string]string) (*domain.PaymentResult, error) {
	// MP webhooks send a notification containing type/id
	paymentID := params["id"]
	if paymentID == "" {
		paymentID = params["payment_id"]
	}
	if paymentID == "" {
		return nil, errors.New("missing mercadopago payment_id/id parameter")
	}

	// For simulation: we approve any webhook notification
	fmt.Printf("[MercadoPagoAdapter] Confirming payment with id %s\n", paymentID)

	return &domain.PaymentResult{
		GatewayReference: paymentID,
		Status:           domain.StatusApproved,
	}, nil
}
