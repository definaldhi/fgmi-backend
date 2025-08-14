package services

import (
	"context"
	"encoding/json"
	"errors"
	"fgmi-backend/internal/models"
	"fgmi-backend/internal/repositories"
	"fgmi-backend/pkg/midtrans"
	"fgmi-backend/pkg/redis"
	"fmt"
	"strconv"

	"gorm.io/gorm"
)

type MidtransWebhookPayload struct {
	TransactionStatus string `json:"transaction_status"`
	OrderID           string `json:"order_id"`
	StatusCode        string `json:"status_code"`
	GrossAmount       string `json:"gross_amount"`
	SignatureKey      string `json:"signature_key"`
	PaymentType       string `json:"payment_type"`
	SettlementTime    string `json:"settlement_time"`
	// Tambah field lain jika perlu
}

type MembershipWebhookService struct {
	db         *gorm.DB
	memberRepo repositories.MemberRepository
}

func NewMembershipWebhookService(db *gorm.DB, memberRepo repositories.MemberRepository) *MembershipWebhookService {
	return &MembershipWebhookService{db, memberRepo}
}

func (s *MembershipWebhookService) HandleWebhook(payload *MidtransWebhookPayload, rawPayloadString string) error {
	// 1. Verifikasi signature
	if !midtrans.VerifySignature(payload.OrderID, payload.StatusCode, payload.GrossAmount, payload.SignatureKey) {
		return errors.New("invalid signature from Midtrans")
	}

	// 2. Cek status transaksi final (settlement atau capture)
	if payload.TransactionStatus != "settlement" && payload.TransactionStatus != "capture" {
		// transaksi belum selesai, abaikan
		return nil
	}

	ctx := context.Background()
	cacheKey := fmt.Sprintf("membership:%s", payload.OrderID)

	// 3. Ambil data MembershipForm dari Redis
	formJSON, err := redis.Get(ctx, cacheKey)
	if err != nil {
		return fmt.Errorf("membership data not found for orderID %s: %w", payload.OrderID, err)
	}

	var form MembershipForm
	if err := json.Unmarshal([]byte(formJSON), &form); err != nil {
		return fmt.Errorf("failed to unmarshal membership form from cache: %w", err)
	}

	// 4. Simpan data ke DB dengan transaksi atomic
	err = s.db.Transaction(func(tx *gorm.DB) error {
		// Buat member baru
		member := &models.Member{
			Email:               form.Email,
			FullName:            form.FullName,
			PhoneNumber:         form.PhoneNumber,
			Segment:             form.Segment,
			Institution:         form.Institution,
			InterestAreas:       form.InterestAreas,
			MembershipPackageID: form.MembershipPackageID,
		}

		if err := tx.Create(member).Error; err != nil {
			return err
		}

		// Parse gross_amount ke int64
		amount, err := strconv.ParseInt(payload.GrossAmount, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid gross amount: %v", err)
		}

		// Buat record payment
		payment := &models.Payment{
			MemberID:   &member.MemberID,
			OrderID:    payload.OrderID,
			Email:      member.Email,
			Amount:     amount,
			Method:     payload.PaymentType,
			Gateway:    "Midtrans",
			Status:     "Success",
			RawPayload: json.RawMessage(rawPayloadString),
		}

		if err := tx.Create(payment).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return err
	}

	// 5. Hapus cache Redis setelah sukses
	redis.RDB.Del(ctx, cacheKey)

	return nil
}
