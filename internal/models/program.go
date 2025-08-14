package models

import (
	"time"

	"github.com/google/uuid"
)

type Program struct {
	ProgramID   uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"program_id"`
	ProgramName string    `gorm:"type:varchar(255);not null" json:"program_name"`
	Category    string    `gorm:"type:varchar(50);not null;check:category IN ('Webinar','Bootcamp','Training','Other')" json:"category"`
	Description string    `gorm:"type:text" json:"description"`
	StartDate   time.Time `gorm:"type:timestamptz" json:"start_date"`
	EndDate     time.Time `gorm:"type:timestamptz" json:"end_date"`
	Status      string    `gorm:"type:varchar(50);default:'Active';check:status IN ('Active','Closed')" json:"status"`
	CreatedAt   time.Time `gorm:"type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt   time.Time `gorm:"type:timestamptz;default:now()" json:"updated_at"`
}
