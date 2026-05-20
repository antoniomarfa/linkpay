package main

import (
	"fmt"
	"os"

	"github.com/antoniomarfa/hexatools/infrastructure/middleware"
	"github.com/gin-gonic/gin"

	"linkpay/adapters/db"
	"linkpay/adapters/gateways"
	"linkpay/adapters/http"
	"linkpay/domain"
	"linkpay/domain/usecase"
)

func main() {
	fmt.Println("🚀 Inicializando LinkPay...")

	// 1. Instanciar el adaptador secundario (Base de datos en memoria para el demo)
	repo := db.NewMemoryPaymentRepository()

	// 2. Cargar configuraciones (con valores por defecto seguros para sandbox de pruebas)
	flowAPIKey := getEnv("FLOW_API_KEY", "705C2B4E12F5DBE47B0E687A")
	flowSecret := getEnv("FLOW_SECRET_KEY", "af9d8c474d2b270a6c6e7592cf1a00a89d7ea762")
	flowURL := getEnv("FLOW_API_URL", "https://sandbox.flow.cl/api")

	mpToken := getEnv("MERCADOPAGO_ACCESS_TOKEN", "TEST-access-token-123456")
	
	tbCommerce := getEnv("TRANSBANK_COMMERCE_CODE", "597020000540")
	tbAPIKey := getEnv("TRANSBANK_API_KEY", "579B532A7440BB0C9079DED543256115E0302859")

	// 3. Instanciar los adaptadores de pasarelas de pago
	flowAdapter := gateways.NewFlowAdapter(flowAPIKey, flowSecret, flowURL)
	mpAdapter := gateways.NewMercadoPagoAdapter(mpToken)
	tbAdapter := gateways.NewTransbankAdapter(tbCommerce, tbAPIKey)

	paymentGateways := map[domain.GatewayType]domain.PaymentGateway{
		domain.GatewayFlow:        flowAdapter,
		domain.GatewayMercadoPago: mpAdapter,
		domain.GatewayTransbank:   tbAdapter,
	}

	// 4. Instanciar el Caso de Uso (Core de la arquitectura hexagonal)
	paymentUseCase := usecase.NewPaymentUseCase(repo, paymentGateways)

	// 5. Instanciar el adaptador primario (HTTP Handler)
	paymentHandler := http.NewPaymentHandler(paymentUseCase)

	// 6. Configurar el servidor HTTP con Gin
	r := gin.Default()

	// Utilizar el Middleware CORS preconfigurado de hexatools
	r.Use(middleware.CORSMiddleware())

	// 7. Definir las rutas de la API
	api := r.Group("/api")
	{
		// Crear un pago nuevo (especificando pasarela en el body JSON)
		api.POST("/payments", paymentHandler.CreatePayment)
		
		// Obtener detalles de un pago específico
		api.GET("/payments/:id", paymentHandler.GetPayment)
		
		// Webhooks y confirmaciones (aceptan tanto GET como POST según la pasarela)
		api.GET("/payments/webhook/:gateway", paymentHandler.ConfirmPayment)
		api.POST("/payments/webhook/:gateway", paymentHandler.ConfirmPayment)
	}

	port := getEnv("PORT", "8080")
	fmt.Printf("✅ Servidor HTTP iniciado correctamente en puerto %s\n", port)
	if err := r.Run(":" + port); err != nil {
		fmt.Printf("❌ Error al iniciar el servidor: %v\n", err)
		os.Exit(1)
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
