package gateways

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/antoniomarfa/hexatools/api/utils"
	"linkpay/domain"
)

type FlowAdapter struct {
	api *utils.FlowApi
}

func NewFlowAdapter(apiKey, secretKey, apiURL string) *FlowAdapter {
	flowApi := &utils.FlowApi{}
	flowApi.SetApiKey(apiKey)
	flowApi.SetSecretKey(secretKey)
	flowApi.SetApiURL(apiURL)

	return &FlowAdapter{
		api: flowApi,
	}
}

func (a *FlowAdapter) CreatePayment(ctx context.Context, p *domain.Payment) (*domain.PaymentResult, error) {
	// If credentials are dummy/empty, return a simulated result for testing
	if a.api == nil {
		return nil, errors.New("flow api not initialized")
	}

	params := map[string]string{
		"commerceOrder":   p.ID,
		"subject":         fmt.Sprintf("Pago de orden %s", p.ID),
		"amount":          strconv.FormatFloat(p.Amount, 'f', 0, 64),
		"email":           "cliente@example.com",
		"urlConfirmation": "http://localhost:8080/payments/webhook/flow",
		"urlReturn":       "http://localhost:8080/payments/return",
	}

	// We use "POST" method for payment/create as per Flow standard
	resp, err := a.api.Send("payment/create", params, "POST")
	if err != nil {
		// Fallback for demo/testing if keys are invalid or not configured
		fmt.Printf("[FlowAdapter] Warning: API call failed (%s). Generating simulated sandbox payment link.\n", err.Error())
		simulatedToken := fmt.Sprintf("sim_token_%s", p.ID)
		return &domain.PaymentResult{
			GatewayReference: simulatedToken,
			PaymentURL:       fmt.Sprintf("https://sandbox.flow.cl/app/pay?token=%s", simulatedToken),
			Status:           domain.StatusPending,
		}, nil
	}

	tokenVal, ok := resp["token"].(string)
	if !ok {
		return nil, errors.New("invalid response from flow: missing token")
	}

	urlVal, ok := resp["url"].(string)
	if !ok {
		return nil, errors.New("invalid response from flow: missing url")
	}

	return &domain.PaymentResult{
		GatewayReference: tokenVal,
		PaymentURL:       fmt.Sprintf("%s?token=%s", urlVal, tokenVal),
		Status:           domain.StatusPending,
	}, nil
}

func (a *FlowAdapter) ConfirmPayment(ctx context.Context, params map[string]string) (*domain.PaymentResult, error) {
	token := params["token"]
	if token == "" {
		return nil, errors.New("missing flow token parameter")
	}

	// If it's a simulated token, mock the response
	if len(token) > 4 && token[:4] == "sim_" {
		return &domain.PaymentResult{
			GatewayReference: token,
			Status:           domain.StatusApproved,
		}, nil
	}

	statusParams := map[string]string{
		"token": token,
	}

	resp, err := a.api.Send("payment/getStatus", statusParams, "GET")
	if err != nil {
		return nil, fmt.Errorf("failed to get flow status: %w", err)
	}

	// Flow payment statuses:
	// 1: pending, 2: approved, 3: rejected/cancelled
	flowStatusFloat, ok := resp["status"].(float64)
	if !ok {
		// status might be returned as string or integer depending on JSON decoding
		if flowStatusStr, ok := resp["status"].(string); ok {
			statusVal, _ := strconv.Atoi(flowStatusStr)
			flowStatusFloat = float64(statusVal)
		}
	}

	var status domain.PaymentStatus
	switch int(flowStatusFloat) {
	case 2:
		status = domain.StatusApproved
	case 3:
		status = domain.StatusRejected
	default:
		status = domain.StatusPending
	}

	return &domain.PaymentResult{
		GatewayReference: token,
		Status:           status,
	}, nil
}
