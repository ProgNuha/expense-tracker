package models

import (
	"time"

	"gorm.io/gorm"
)

type Expense struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	UserID      uint           `gorm:"not null" json:"user_id"`
	CategoryID  uint           `gorm:"not null" json:"category_id"`
	Amount      float64        `gorm:"not null" json:"amount"`
	Description string         `gorm:"type:text" json:"description"`
	Date        time.Time      `gorm:"not null" json:"date"`
	User        User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Category    Category       `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}
