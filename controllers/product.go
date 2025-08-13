package controllers

import (
    "net/http"
    "gudang/config"
    "gudang/models"
    "github.com/gin-gonic/gin"
)

func GetAllProducts(c *gin.Context) {
    var products []models.Product
    config.DB.Find(&products)
    c.JSON(http.StatusOK, products)
}

func GetProductByID(c *gin.Context) {
    id := c.Param("id")
    var product models.Product
    if err := config.DB.First(&product, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
        return
    }
    c.JSON(http.StatusOK, product)
}

func CreateProduct(c *gin.Context) {
    var product models.Product
    if err := c.ShouldBindJSON(&product); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    config.DB.Create(&product)
    c.JSON(http.StatusOK, product)
}

func UpdateProduct(c *gin.Context) {
    id := c.Param("id")
    var product models.Product
    if err := config.DB.First(&product, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
        return
    }
    if err := c.ShouldBindJSON(&product); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    config.DB.Save(&product)
    c.JSON(http.StatusOK, product)
}

func DeleteProduct(c *gin.Context) {
    id := c.Param("id")
    var product models.Product
    if err := config.DB.First(&product, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
        return
    }
        // Hapus semua riwayat stok untuk produk ini
    config.DB.Unscoped().Where("product_id = ?", id).Delete(&models.StockMovement{})

    // Hapus produk secara permanen (hard delete)
    config.DB.Unscoped().Delete(&product)
    c.JSON(http.StatusOK, gin.H{"message": "Produk dihapus"})
}