package controllers

import (
	"gudang/config"
	"gudang/models"
	"net/http"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func StockIn(c *gin.Context) {
    var input struct {
        ProductID uint `json:"product_id" binding:"required"`
        Quantity  int  `json:"quantity" binding:"required"`
    }
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Update stok produk
    config.DB.Model(&models.Product{}).Where("id = ?", input.ProductID).
        Update("stock", gorm.Expr("stock + ?", input.Quantity))

    // Catat riwayat stok masuk
    movement := models.StockMovement{
        ProductID:    input.ProductID,
        Quantity:    input.Quantity,
        MovementType: "IN",
        Description:  "Stok masuk dari supplier",
    }
    config.DB.Create(&movement)

    c.JSON(http.StatusOK, gin.H{"message": "Stok berhasil ditambah!"})
}

func StockOut(c *gin.Context) {
    var input struct {
        ProductID uint `json:"product_id" binding:"required"`
        Quantity  int  `json:"quantity" binding:"required"`
    }
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Cek stok cukup
    var product models.Product
    if err := config.DB.First(&product, input.ProductID).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
        return
    }
    if product.Stock < input.Quantity {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Stok tidak cukup"})
        return
    }

    // Update stok
    config.DB.Model(&product).Update("stock", product.Stock-input.Quantity)

    // Catat riwayat stok keluar
    movement := models.StockMovement{
        ProductID:    input.ProductID,
        Quantity:    input.Quantity,
        MovementType: "OUT",
        Description:  "Stok keluar untuk penjualan",
    }
    config.DB.Create(&movement)

    c.JSON(http.StatusOK, gin.H{"message": "Stok berhasil dikurangi!"})
}

func GetStockHistory(c *gin.Context) {
    var movements []models.StockMovement
    config.DB.Find(&movements)
    c.JSON(http.StatusOK, movements)
}

func GetLowStockProducts(c *gin.Context) {
    var products []models.Product
    config.DB.Where("stock < 5").Find(&products)
    c.JSON(http.StatusOK, products)
}