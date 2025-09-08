package models

import "gorm.io/gorm"

// Weather — модель для хранения данных о погоде (только air temp, без ground)
type Weather struct {
    gorm.Model
    Sol             int     `gorm:"primaryKey"` // Sol как PK
    TerrestrialDate string  `gorm:"type:date"`  // YYYY-MM-DD
    Ls              float64 // Solar longitude
    Season          string  // "Month X"
    MinTemp         float64 // °C
    MaxTemp         float64 // °C
    Pressure        float64 // Pa
    WindSpeed       *float64 // m/s, nullable (nil если "--")
    WindDirection   string  // e.g. "E" or "--"
    Sunrise         string  // "HH:MM" local TZ
    Sunset          string  // "HH:MM" local TZ
    AtmoOpacity     string  // e.g. "Sunny"
}