package config

import (
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "gudang/models"
)

var DB *gorm.DB

func ConnectDB() {
    dsn := "host=localhost user=postgres password=123456 dbname=gudang-db port=5433 sslmode=disable"
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        panic("Gagal terhubung ke database!")
    }
    DB = db
    // Auto-migrate models
    DB.AutoMigrate(&models.Product{}, &models.StockMovement{})
}