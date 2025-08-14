package services

import (
	"context"
	"errors"
	"fgmi-backend/config"
	"fgmi-backend/internal/models"
	"fgmi-backend/pkg/midtrans"
	"fgmi-backend/pkg/redis"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MembershipForm struct {
	Email               string    `json:"email" binding:"required,email"`
	FullName            string    `json:"full_name" binding:"required"`
	PhoneNumber         string    `json:"phone_number" binding:"required,min=10"`
	Segment             string    `json:"segment" binding:"required,oneof=Student 'Fresh Graduate' Professional"`
	Institution         string    `json:"institution" binding:"required"`
	InterestAreas       string    `json:"interest_areas"` // comma-separated atau JSON string
	MembershipPackageID uuid.UUID `json:"membership_package_id" binding:"required"`
}

type MembershipService struct{}

func NewMembershipService() *MembershipService {
	return &MembershipService{}
}

func (s *MembershipService) CreateMembership(form *MembershipForm) (map[string]interface{}, error) {
	// 1. Basic validation (binding tag di Gin juga akan bantu)
	if form.Email == "" || form.FullName == "" || form.PhoneNumber == "" ||
		form.Segment == "" || form.Institution == "" || form.MembershipPackageID == uuid.Nil {
		return nil, errors.New("missing required fields")
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(form.Email) {
		return nil, errors.New("invalid email format")
	}

	phoneDigits := regexp.MustCompile(`\d+`)
	if len(phoneDigits.FindString(form.PhoneNumber)) < 10 {
		return nil, errors.New("phone number must have at least 10 digits")
	}

	allowedSegments := map[string]bool{"Student": true, "Fresh Graduate": true, "Professional": true}
	if !allowedSegments[form.Segment] {
		return nil, errors.New("invalid segment value")
	}

	// 2. Check MembershipPackageID exists & get its price (amount)
	var membershipPackage models.MembershipPackage
	if err := config.DB.First(&membershipPackage, "package_id = ?", form.MembershipPackageID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("membership package not found")
		}
		return nil, err
	}

	amount := membershipPackage.Price // price dalam satuan rupiah, int64

	form.InterestAreas = strings.TrimSpace(form.InterestAreas)

	// 3. Generate OrderID untuk transaksi
	orderID := uuid.NewString()

	// 4. Request QRIS Midtrans
	midtransResp, err := midtrans.CreateQris(orderID, amount)
	if err != nil {
		return nil, err
	}

	// 5. Simpan payload form ke Redis sementara (TTL 24 jam)
	ctx := context.Background()
	cacheKey := fmt.Sprintf("membership:%s", orderID)
	if err := redis.SetJSON(ctx, cacheKey, form, 24*time.Hour); err != nil {
		return nil, err
	}

	// 6. Return data ke client (orderID, amount, qris url)
	return map[string]interface{}{
		"order_id": orderID,
		"amount":   amount,
		"qris_url": midtransResp.Actions[0].URL,
	}, nil
}
