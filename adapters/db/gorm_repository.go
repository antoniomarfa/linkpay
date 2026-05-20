package db

import (
	"context"
	"errors"
	"time"

	"github.com/antoniomarfa/hexatools/infrastructure"
	"github.com/antoniomarfa/hexatools/wrappers"
	"gorm.io/gorm"

	"linkpay/domain"
)

type PaymentModel struct {
	ID               string    `gorm:"primaryKey;type:varchar(50)"`
	Amount           float64   `gorm:"type:numeric(15,2)"`
	Currency         string    `gorm:"type:varchar(10)"`
	Status           string    `gorm:"type:varchar(20)"`
	Gateway          string    `gorm:"type:varchar(30)"`
	GatewayReference string    `gorm:"type:varchar(255)"`
	PaymentURL       string    `gorm:"type:text"`
	CreatedAt        time.Time `gorm:"autoCreateTime"`
}

func (PaymentModel) TableName() string {
	return "payments"
}

type GormPaymentRepository struct {
	db *gorm.DB
}

func NewGormPaymentRepository(db *gorm.DB) (*GormPaymentRepository, error) {
	// AutoMigrate the table automatically at startup
	if err := db.AutoMigrate(&PaymentModel{}); err != nil {
		return nil, err
	}

	return &GormPaymentRepository{
		db: db,
	}, nil
}

func (r *GormPaymentRepository) Save(ctx context.Context, p *domain.Payment) error {
	// Utilizar multi-tenant schema switching mediante el helper de hexatools
	db := infrastructure.GetDBWithSchema(ctx, r.db)
	model := r.fromDomain(p)
	return db.Create(model).Error
}

func (r *GormPaymentRepository) GetByID(ctx context.Context, id string) (*domain.Payment, error) {
	db := infrastructure.GetDBWithSchema(ctx, r.db)
	var model PaymentModel
	if err := db.First(&model, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, wrappers.NewNonExistentErr(err)
		}
		return nil, err
	}
	return r.toDomain(&model), nil
}

func (r *GormPaymentRepository) Update(ctx context.Context, p *domain.Payment) error {
	db := infrastructure.GetDBWithSchema(ctx, r.db)
	model := r.fromDomain(p)
	return db.Save(model).Error
}

func (r *GormPaymentRepository) toDomain(m *PaymentModel) *domain.Payment {
	return &domain.Payment{
		ID:               m.ID,
		Amount:           m.Amount,
		Currency:         m.Currency,
		Status:           domain.PaymentStatus(m.Status),
		Gateway:          domain.GatewayType(m.Gateway),
		GatewayReference: m.GatewayReference,
		PaymentURL:       m.PaymentURL,
		CreatedAt:        m.CreatedAt,
	}
}

func (r *GormPaymentRepository) fromDomain(d *domain.Payment) *PaymentModel {
	return &PaymentModel{
		ID:               d.ID,
		Amount:           d.Amount,
		Currency:         d.Currency,
		Status:           string(d.Status),
		Gateway:          string(d.Gateway),
		GatewayReference: d.GatewayReference,
		PaymentURL:       d.PaymentURL,
		CreatedAt:        d.CreatedAt,
	}
}
