package models

import "gorm.io/gorm"

type Subscription struct {
	gorm.Model
	ID      uint   `gorm:"primaryKey"`
	UserID  uint   `json:"user_id"`
	Country string `json:"country"`
}
