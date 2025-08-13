package models

import "gorm.io/gorm"

type Product struct {
    gorm.Model
    Name     string  `gorm:"not null" json:"name"`
    Category string  `json:"category"`
    Stock    int     `gorm:"default:0" json:"stock"`
    Price    float64 `json:"price"`
}