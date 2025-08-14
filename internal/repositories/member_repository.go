package repositories

import (
	"fgmi-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MemberRepository interface {
	Create(member *models.Member) error
	GetByID(id uuid.UUID) (*models.Member, error)
}

type memberRepository struct {
	db *gorm.DB
}

func NewMemberRepository(db *gorm.DB) MemberRepository {
	return &memberRepository{db}
}

func (r *memberRepository) Create(member *models.Member) error {
	return r.db.Create(member).Error
}

func (r *memberRepository) GetByID(id uuid.UUID) (*models.Member, error) {
	var member models.Member
	if err := r.db.Preload("MembershipPackage").
		First(&member, "member_id = ?", id).Error; err != nil {
		return nil, err
	}
	return &member, nil
}
