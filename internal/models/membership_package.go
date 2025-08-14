package models

import (
	"time"

	"github.com/google/uuid"
)

type MembershipPackage struct {
	PackageID   uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"package_id"`
	PackageName string    `gorm:"size:50;unique;not null" json:"package_name"`
	Price       int64     `gorm:"not null" json:"price"`
	Description string    `json:"description"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	Members     []Member  `gorm:"foreignKey:MembershipPackageID"`
}
