package models

import "gorm.io/gorm"

type Weather struct {
	gorm.Model
	City      string
	Temp      float64
	Condition string
}
