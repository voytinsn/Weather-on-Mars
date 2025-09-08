package db

import (
    "log"
    "os"

    "mars-weather/models"
    "mars-weather/services"

    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
    // DSN: Адаптируй под свой Docker (user/pass/db из docker-compose)
    dsn := os.Getenv("DB_DSN") // Или hardcode: "host=localhost port=5432 user=postgres password=pass dbname=mars_weather sslmode=disable"
    if dsn == "" {
        dsn = "host=localhost port=5432 user=postgres password=pass dbname=mars_weather sslmode=disable"
    }

    var err error
    DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatal("Failed to connect to PostgreSQL:", err)
    }

    // Auto-migrate: Создаст таблицу если нет
    if err := DB.AutoMigrate(&models.Weather{}); err != nil {
        log.Fatal("Failed to migrate:", err)
    }

    // Загрузка данных если БД пуста
    var count int64
    DB.Model(&models.Weather{}).Count(&count)
    if count == 0 {
        log.Println("Loading data into DB...")
        data, err := services.FetchAllData()
        if err != nil {
            log.Fatal("Failed to fetch data:", err)
        }
        if err := DB.CreateInBatches(data, 100).Error; err != nil {
            log.Fatal("Failed to insert data:", err)
        }
        log.Printf("Loaded %d records into PostgreSQL", len(data))
    } else {
        log.Printf("DB already has %d records, skipping load", count)
    }
}