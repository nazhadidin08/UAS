package routes

import (
    "github.com/gin-gonic/gin"
    "gudang/controllers"
)

func SetupRoutes() *gin.Engine {
    r := gin.Default()

    // Product Routes
    r.GET("/products", controllers.GetAllProducts)
    r.GET("/products/:id", controllers.GetProductByID)
    r.POST("/products", controllers.CreateProduct)
    r.PUT("/products/:id", controllers.UpdateProduct)
    r.DELETE("/products/:id", controllers.DeleteProduct)

    // Stock Routes
    r.POST("/stock/in", controllers.StockIn)
    r.POST("/stock/out", controllers.StockOut)
    r.GET("/stock/history", controllers.GetStockHistory)
    r.GET("/stock/low", controllers.GetLowStockProducts)

    return r
}