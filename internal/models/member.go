package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Member struct {
	MemberID            uuid.UUID         `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"member_id"`
	FullName            string            `gorm:"size:255;not null" json:"full_name"`
	Email               string            `gorm:"size:255;not null;unique" json:"email"`
	PhoneNumber         string            `gorm:"size:50" json:"phone_number"`
	Segment             string            `gorm:"type:varchar(50);not null;check:segment IN ('Student','Fresh Graduate','Professional')" json:"segment"`
	Institution         string            `gorm:"size:255" json:"institution"`
	InterestAreas       string            `json:"interest_areas"`
	MembershipPackageID uuid.UUID         `gorm:"type:uuid" json:"membership_package_id"`
	MembershipPackage   MembershipPackage `gorm:"foreignKey:MembershipPackageID"`
	JoinDate            time.Time         `gorm:"default:now()" json:"join_date"`
	Status              string            `gorm:"type:varchar(20);default:'Active';check:status IN ('Active','Inactive')" json:"status"`
	CreatedAt           time.Time         `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt           time.Time         `gorm:"autoUpdateTime" json:"updated_at"`
}

func (m *Member) BeforeCreate(tx *gorm.DB) (err error) {
	m.MemberID = uuid.New()
	return
}
