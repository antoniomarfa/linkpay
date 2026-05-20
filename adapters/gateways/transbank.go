package gateways

import (
	"context"
	"errors"
	"fmt"

	"linkpay/domain"
)

type TransbankAdapter struct {
	commerceCode string
	apiKey       string
}

func NewTransbankAdapter(commerceCode, apiKey string) *TransbankAdapter {
	return &TransbankAdapter{
		commerceCode: commerceCode,
		apiKey:       apiKey,
	}
}

func (a *TransbankAdapter) CreatePayment(ctx context.Context, p *domain.Payment) (*domain.PaymentResult, error) {
	// Transbank Webpay Plus starts a transaction and returns a token and redirect URL
	fmt.Printf("[TransbankAdapter] Creating transaction in Webpay Plus for amount %.2f\n", p.Amount)

	tbToken := fmt.Sprintf("tb_token_%s", p.ID)
	redirectURL := "https://webpay3gint.transbank.cl/rswebpaytransaction/pages/webpay-plus/redir.cgi"

	return &domain.PaymentResult{
		GatewayReference: tbToken,
		PaymentURL:       fmt.Sprintf("%s?token_ws=%s", redirectURL, tbToken),
		Status:           domain.StatusPending,
	}, nil
}

func (a *TransbankAdapter) ConfirmPayment(ctx context.Context, params map[string]string) (*domain.PaymentResult, error) {
	// Transbank redirects back to the commerce return URL, sending a token_ws via GET/POST
	token := params["token_ws"]
	if token == "" {
		return nil, errors.New("missing transbank token_ws parameter")
	}

	fmt.Printf("[TransbankAdapter] Confirming Webpay transaction with token %s\n", token)

	return &domain.PaymentResult{
		GatewayReference: token,
		Status:           domain.StatusApproved,
	}, nil
}
