package models

import "gorm.io/gorm"

type StockMovement struct {
    gorm.Model
    ProductID    uint    `gorm:"not null" json:"product_id"`
    Product      Product `gorm:"constraint:OnDelete:CASCADE;"` // relasi ke Product
    Quantity     int     `gorm:"not null" json:"quantity"`
    MovementType string  `gorm:"type:varchar(10);check:movement_type IN ('IN', 'OUT')" json:"movement_type"`
    Description  string  `json:"description"`
}
