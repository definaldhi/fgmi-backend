package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Payment struct {
	PaymentID            uuid.UUID  `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"payment_id"`
	OrderID              string     `gorm:"size:100;uniqueIndex;not null" json:"order_id"`
	Email                string     `gorm:"size:255;not null" json:"email"`
	MemberID             *uuid.UUID `gorm:"type:uuid" json:"member_id"`       // nullable FK
	RegistrationID       *uuid.UUID `gorm:"type:uuid" json:"registration_id"` // nullable FK
	Amount               int64      `gorm:"not null" json:"amount"`
	Currency             string     `gorm:"size:10;default:'IDR'" json:"currency"`
	Method               string     `gorm:"size:50;check:method IN ('QRIS')" json:"method"`
	Gateway              string     `gorm:"size:50;check:gateway IN ('Midtrans')" json:"gateway"`
	GatewayTransactionID string     `gorm:"size:255" json:"gateway_transaction_id"`
	Status               string     `gorm:"size:50;check:status IN ('Success','Pending','Expired','Failed')" json:"status"`
	RawPayload           []byte     `json:"raw_payload"` // use []byte for jsonb
	PaidAt               *time.Time `json:"paid_at"`
	CreatedAt            time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt            time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (p *Payment) BeforeCreate(tx *gorm.DB) (err error) {
	p.PaymentID = uuid.New()
	return
}
