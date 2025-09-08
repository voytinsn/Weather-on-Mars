package main

import (
    "fmt"
    "math"
    "net/http"
    "strconv"
    "strings"
    "time"

    "github.com/gin-gonic/gin"

    "mars-weather/db"
    "mars-weather/models"
)

type MonthStats struct {
    AvgTemp       float64   `json:"avg_temp_c"`              // Среднее от ежедневных (min+max)/2
    MinTempAll    float64   `json:"min_temp_all_c"`
    MaxTempAll    float64   `json:"max_temp_all_c"`
    AvgPressure   float64   `json:"avg_pressure_pa"`
    MinPressure   float64   `json:"min_pressure_pa"`
    MaxPressure   float64   `json:"max_pressure_pa"`
    AvgWindSpeed  *float64  `json:"avg_wind_speed_ms,omitempty"` // Nullable, только если есть данные
    SunriseTypical string   `json:"sunrise_typical_hh_mm"`
    SunsetTypical string   `json:"sunset_typical_hh_mm"`
}

type MonthDates struct {
    FirstDate     string `json:"first_date"`     // YYYY-MM-DD
    FirstSol      int    `json:"first_sol"`
    LastDate      string `json:"last_date"`
    LastSol       int    `json:"last_sol"`
    EarthDaysDiff int    `json:"earth_days_between"`
}

type Response struct {
    Stats MonthStats  `json:"statistics"`
    Dates MonthDates  `json:"dates_in_last_year"`
}

func main() {
    db.InitDB()
    r := gin.Default()

    r.GET("/month/:month", getMonthData)

    r.Run(":8080")
}

func getMonthData(c *gin.Context) {
    monthStr := c.Param("month")
    monthNum, err := strconv.Atoi(monthStr)
    if err != nil || monthNum < 1 || monthNum > 12 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid month: must be 1-12"})
        return
    }
    targetSeason := fmt.Sprintf("Month %d", monthNum)

    var records []models.Weather
    if err := db.DB.Where("season = ?", targetSeason).Find(&records).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Database query failed"})
        return
    }
    if len(records) == 0 {
        c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("No data for %s", targetSeason)})
        return
    }

    // 2.a: Статистика за все время
    var sumDailyAvg, sumMin, sumMax, sumPressure, sumWind float64
    var countTemp, countPressure, countWind int
    minTempAll, maxTempAll := records[0].MinTemp, records[0].MaxTemp
    minPressure, maxPressure := records[0].Pressure, records[0].Pressure

    for _, rec := range records {
        dailyAvg := (rec.MinTemp + rec.MaxTemp) / 2
        sumDailyAvg += dailyAvg
        sumMin += rec.MinTemp
        sumMax += rec.MaxTemp

        if rec.MinTemp < minTempAll { minTempAll = rec.MinTemp }
        if rec.MaxTemp > maxTempAll { maxTempAll = rec.MaxTemp }

        sumPressure += rec.Pressure
        countPressure++
        if rec.Pressure < minPressure { minPressure = rec.Pressure }
        if rec.Pressure > maxPressure { maxPressure = rec.Pressure }

        if rec.WindSpeed != nil {
            sumWind += *rec.WindSpeed
            countWind++
        }
        countTemp++
    }

    avgTemp := sumDailyAvg / float64(countTemp)
    avgPressure := sumPressure / float64(countPressure)
    var avgWind *float64
    if countWind > 0 {
        aw := sumWind / float64(countWind)
        avgWind = &aw
    }

    // Типичные sunrise/sunset вычислим ниже в 2.b (для последнего года)

    stats := MonthStats{
        AvgTemp:       avgTemp,
        MinTempAll:    minTempAll,
        MaxTempAll:    maxTempAll,
        AvgPressure:   avgPressure,
        MinPressure:   minPressure,
        MaxPressure:   maxPressure,
        AvgWindSpeed:  avgWind,
        SunriseTypical: "", // Заполним ниже
        SunsetTypical: "", // Заполним ниже
    }

    // 2.b: Даты в последнем году (MY = floor(ls / 360))
    type MYGroup struct {
        MY     int
        MinSol int
        MaxSol int
        MinDate time.Time
        MaxDate time.Time
    }
    myGroups := make(map[int]*MYGroup)
    for _, rec := range records {
        my := int(math.Floor(rec.Ls / 360))
        t, _ := time.Parse("2006-01-02", rec.TerrestrialDate)

        if g, exists := myGroups[my]; !exists {
            myGroups[my] = &MYGroup{MY: my, MinSol: rec.Sol, MaxSol: rec.Sol, MinDate: t, MaxDate: t}
        } else {
            if rec.Sol < g.MinSol {
                g.MinSol = rec.Sol
                g.MinDate = t
            }
            if rec.Sol > g.MaxSol {
                g.MaxSol = rec.Sol
                g.MaxDate = t
            }
        }
    }

    var maxMY int
    for my := range myGroups {
        if my > maxMY { maxMY = my }
    }
    lastGroup, exists := myGroups[maxMY]
    if !exists {
        c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("No data in last year for %s", targetSeason)})
        return
    }

    daysDiff := int(lastGroup.MaxDate.Sub(lastGroup.MinDate).Hours() / 24)

    // Типичные sunrise/sunset: средние по записям последнего года для этого месяца
    var lastYearRecords []models.Weather
    db.DB.Where("season = ? AND ls >= ? AND ls < ?", targetSeason, float64(maxMY*360), float64((maxMY+1)*360)).Find(&lastYearRecords)

    var sumSunriseH, sumSunriseM, sumSunsetH, sumSunsetM float64
    var countSunrise, countSunset int

    for _, rec := range lastYearRecords {
        // Sunrise
        if rec.Sunrise != "--" {
            if parts := strings.Split(rec.Sunrise, ":"); len(parts) == 2 {
                if h, err := strconv.Atoi(parts[0]); err == nil {
                    if m, err := strconv.Atoi(parts[1]); err == nil {
                        sumSunriseH += float64(h)
                        sumSunriseM += float64(m)
                        countSunrise++
                    }
                }
            }
        }

        // Sunset
        if rec.Sunset != "--" {
            if parts := strings.Split(rec.Sunset, ":"); len(parts) == 2 {
                if h, err := strconv.Atoi(parts[0]); err == nil {
                    if m, err := strconv.Atoi(parts[1]); err == nil {
                        sumSunsetH += float64(h)
                        sumSunsetM += float64(m)
                        countSunset++
                    }
                }
            }
        }
    }

    var sunriseTypical, sunsetTypical string
    if countSunrise > 0 {
        avgSunriseH := int(sumSunriseH / float64(countSunrise))
        avgSunriseM := int(sumSunriseM / float64(countSunrise))
        sunriseTypical = fmt.Sprintf("%02d:%02d", avgSunriseH, avgSunriseM)
    } else {
        sunriseTypical = "N/A"
    }
    if countSunset > 0 {
        avgSunsetH := int(sumSunsetH / float64(countSunset))
        avgSunsetM := int(sumSunsetM / float64(countSunset))
        sunsetTypical = fmt.Sprintf("%02d:%02d", avgSunsetH, avgSunsetM)
    } else {
        sunsetTypical = "N/A"
    }

    stats.SunriseTypical = sunriseTypical
    stats.SunsetTypical = sunsetTypical

    dates := MonthDates{
        FirstDate:     lastGroup.MinDate.Format("2006-01-02"),
        FirstSol:      lastGroup.MinSol,
        LastDate:      lastGroup.MaxDate.Format("2006-01-02"),
        LastSol:       lastGroup.MaxSol,
        EarthDaysDiff: daysDiff,
    }

    resp := Response{Stats: stats, Dates: dates}
    c.JSON(http.StatusOK, resp)
}