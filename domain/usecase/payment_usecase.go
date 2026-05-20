package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/antoniomarfa/hexatools/wrappers"
	"github.com/google/uuid"

	"linkpay/domain"
)

type PaymentUseCaseImpl struct {
	repo     domain.PaymentRepository
	gateways map[domain.GatewayType]domain.PaymentGateway
}

func NewPaymentUseCase(repo domain.PaymentRepository, gateways map[domain.GatewayType]domain.PaymentGateway) *PaymentUseCaseImpl {
	return &PaymentUseCaseImpl{
		repo:     repo,
		gateways: gateways,
	}
}

func (u *PaymentUseCaseImpl) InitiatePayment(ctx context.Context, amount float64, currency string, gatewayType domain.GatewayType) (*domain.Payment, error) {
	if amount <= 0 {
		return nil, wrappers.NewValidationErr(errors.New("amount must be greater than zero"))
	}

	gw, exists := u.gateways[gatewayType]
	if !exists {
		return nil, wrappers.NewValidationErr(fmt.Errorf("unsupported payment gateway: %s", gatewayType))
	}

	paymentID := uuid.New().String()

	p := &domain.Payment{
		ID:        paymentID,
		Amount:    amount,
		Currency:  currency,
		Status:    domain.StatusPending,
		Gateway:   gatewayType,
		CreatedAt: time.Now(),
	}

	// Call the adapter to create payment in external provider
	res, err := gw.CreatePayment(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("failed to create payment on gateway %s: %w", gatewayType, err)
	}

	p.GatewayReference = res.GatewayReference
	p.PaymentURL = res.PaymentURL
	p.Status = res.Status

	// Save to DB / repository
	if err := u.repo.Save(ctx, p); err != nil {
		return nil, fmt.Errorf("failed to save payment: %w", err)
	}

	return p, nil
}

func (u *PaymentUseCaseImpl) ConfirmPayment(ctx context.Context, gatewayType domain.GatewayType, params map[string]string) (*domain.Payment, error) {
	gw, exists := u.gateways[gatewayType]
	if !exists {
		return nil, wrappers.NewValidationErr(fmt.Errorf("unsupported payment gateway: %s", gatewayType))
	}

	// Gateway confirms the payment details
	res, err := gw.ConfirmPayment(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to confirm payment on gateway %s: %w", gatewayType, err)
	}

	// Find the payment by GatewayReference or other keys in DB.
	// In a real database, we would have a query to find payment by gateway_reference.
	// For our simplified repository interface, we might need to match the payment.
	// To support this simply in memory, we can look up if we have the ID directly or find it.
	// Let's first search in the repo. Since our memory repo can get payments, let's look it up.
	// In our simple InMemory repo we only have GetByID. If the parameter contains an order ID (which flow's commerceOrder is p.ID, or Transbank token is tb_token_ID), we can extract the payment ID.
	// Let's design a fallback: if the payment is not found by direct ID, we will scan (or if we can extract it from the reference).
	// Let's implement finding the payment:
	
	var payment *domain.Payment
	
	// Let's try to search by payment ID from params if passed (e.g. commerceOrder/id/token)
	var paymentID string
	if gatewayType == domain.GatewayFlow {
		// Flow uses token or commerceOrder
		paymentID = params["commerceOrder"]
	}
	
	// If paymentID wasn't passed directly, let's scan or reconstruct it
	if paymentID == "" {
		// For simulated Flow/MP/TB we prefix references with e.g. sim_token_ID, mp_pref_ID, tb_token_ID
		ref := res.GatewayReference
		if len(ref) > 10 && ref[:10] == "sim_token_" {
			paymentID = ref[10:]
		} else if len(ref) > 8 && ref[:8] == "mp_pref_" {
			paymentID = ref[8:]
		} else if len(ref) > 9 && ref[:9] == "tb_token_" {
			paymentID = ref[9:]
		} else {
			// fallback: check if the param 'payment_id' is present
			paymentID = params["payment_id"]
		}
	}

	if paymentID == "" {
		return nil, wrappers.NewValidationErr(errors.New("could not determine payment ID from gateway confirmation parameters"))
	}

	payment, err = u.repo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, wrappers.NewNonExistentErr(fmt.Errorf("payment not found for id: %s", paymentID))
	}

	// Update status
	payment.Status = res.Status
	if err := u.repo.Update(ctx, payment); err != nil {
		return nil, fmt.Errorf("failed to update payment: %w", err)
	}

	return payment, nil
}

func (u *PaymentUseCaseImpl) GetPayment(ctx context.Context, id string) (*domain.Payment, error) {
	p, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, wrappers.NewNonExistentErr(fmt.Errorf("payment not found: %s", id))
	}
	return p, nil
}
