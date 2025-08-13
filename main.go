package main

import (
    "gudang/config"
    "gudang/routes"
)

func main() {
    // Koneksi database
    config.ConnectDB()

    // Setup router
    r := routes.SetupRoutes()

    // Jalankan server
    r.Run(":8080")
}