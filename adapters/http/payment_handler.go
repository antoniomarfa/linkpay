package http

import (
	"errors"
	"net/http"

	"github.com/antoniomarfa/hexatools/wrappers"
	"github.com/gin-gonic/gin"

	"linkpay/domain"
)

type PaymentHandler struct {
	useCase domain.PaymentUseCase
}

func NewPaymentHandler(useCase domain.PaymentUseCase) *PaymentHandler {
	return &PaymentHandler{
		useCase: useCase,
	}
}

type CreatePaymentReq struct {
	Amount   float64            `json:"amount" binding:"required"`
	Currency string             `json:"currency" binding:"required"`
	Gateway  domain.GatewayType `json:"gateway" binding:"required"`
}

func (h *PaymentHandler) CreatePayment(c *gin.Context) {
	var req CreatePaymentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body: " + err.Error()})
		return
	}

	p, err := h.useCase.InitiatePayment(c.Request.Context(), req.Amount, req.Currency, req.Gateway)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, p)
}

func (h *PaymentHandler) ConfirmPayment(c *gin.Context) {
	gateway := c.Param("gateway")
	if gateway == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "gateway parameter is required"})
		return
	}

	// Gather all request parameters (from query params and/or form params)
	params := make(map[string]string)
	
	// Query parameters
	for k, v := range c.Request.URL.Query() {
		if len(v) > 0 {
			params[k] = v[0]
		}
	}

	// Form body parameters (POST)
	if err := c.Request.ParseForm(); err == nil {
		for k, v := range c.Request.PostForm {
			if len(v) > 0 {
				params[k] = v[0]
			}
		}
	}

	// Let's also check raw JSON parameter parsing if it's sent as JSON
	var jsonParams map[string]interface{}
	if err := c.ShouldBindJSON(&jsonParams); err == nil {
		for k, v := range jsonParams {
			params[k] = c.GetString(k)
			// fallback: convert interface value to string
			if s, ok := v.(string); ok {
				params[k] = s
			}
		}
	}

	p, err := h.useCase.ConfirmPayment(c.Request.Context(), domain.GatewayType(gateway), params)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "payment confirmed successfully",
		"payment": p,
	})
}

func (h *PaymentHandler) GetPayment(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payment ID is required"})
		return
	}

	p, err := h.useCase.GetPayment(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, p)
}

func (h *PaymentHandler) handleError(c *gin.Context, err error) {
	if errors.Is(err, wrappers.ValidationErr) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if errors.Is(err, wrappers.NonExistentErr) {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	if errors.Is(err, wrappers.UnauthorizedErr) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error: " + err.Error()})
}
