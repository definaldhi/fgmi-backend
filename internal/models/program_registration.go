package models

import (
	"time"

	"github.com/google/uuid"
)

type ProgramRegistration struct {
	RegistrationID uuid.UUID  `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"registration_id"`
	MemberID       *uuid.UUID `gorm:"type:uuid" json:"member_id"`
	ProgramID      uuid.UUID  `gorm:"type:uuid;not null" json:"program_id"`
	ProgramPackage string     `gorm:"type:varchar(50)" json:"program_package"`
	RegisteredAt   time.Time  `gorm:"type:timestamptz;default:now()" json:"registered_at"`
	Source         string     `gorm:"type:varchar(20);check:source IN ('Member','Non-Member')" json:"source"`

	// Relations
	Member  *Member  `gorm:"foreignKey:MemberID" json:"member,omitempty"`
	Program *Program `gorm:"foreignKey:ProgramID" json:"program,omitempty"`
}
