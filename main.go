package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"diskominfo/handlers"
	"diskominfo/repository"
	"diskominfo/services"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
    var err error
    dsn := os.Getenv("DATABASE_URL")
    
    if dsn == "" {
        log.Fatal("DATABASE_URL environment variable is not set")
    }

    DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})

    if err != nil {
        log.Fatal("Gagal terhubung ke database. \n", err)
    }

    fmt.Println("Berhasil terhubung ke database!")
}

func main() {
    // Muat variabel dari file .env
    err := godotenv.Load()
    if err != nil {
        log.Fatalf("Kesalahan saat memuat file .env: %v", err)
    }

    ConnectDB()

    // Setup Repository, 
    staffRepo := repository.NewStaffRepository(DB)
    InformasiPublikRepo := repository.NewInformasiPublikRepository(DB)
    userRepo := repository.NewUserRepository(DB)

    // Setup Service, 
    staffService := services.NewStaffService(staffRepo)
    InformasiPublikService := services.NewInformasiPublikService(InformasiPublikRepo)
    authService := services.NewAuthService(userRepo)
    
    // Setup Handler
    staffHandler := handlers.NewStaffHandler(staffService)
    InformasiPublikHandler := handlers.NewInformasiPublikHandler(InformasiPublikService)
    authHandler := handlers.NewAuthHandler(authService)

    // Setup Router using Gorilla Mux
    router := mux.NewRouter()

    router.HandleFunc("/api/login", authHandler.Login).Methods("POST")
    router.HandleFunc("/api/logout", authHandler.Logout).Methods("POST")

    router.HandleFunc("/api/staff", staffHandler.GetAllData).Methods("GET")
    router.HandleFunc("/api/public-information", InformasiPublikHandler.GetAllData).Methods("GET")
    
    // Start the server
    fmt.Println("Server berjalan di port :8080")
    log.Fatal(http.ListenAndServe(":8080", router))
}