package services

import (
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "strconv"

    "mars-weather/models"
)

// RawWeather — структура для парсинга JSON из API
type RawWeather struct {
    ID                      string  `json:"id"`
    TerrestrialDate         string  `json:"terrestrial_date"`
    Sol                     string  `json:"sol"`
    Ls                      string  `json:"ls"`
    Season                  string  `json:"season"`
    MinTemp                 string  `json:"min_temp"`
    MaxTemp                 string  `json:"max_temp"`
    Pressure                string  `json:"pressure"`
    PressureString          string  `json:"pressure_string"`
    AbsHumidity             string  `json:"abs_humidity"`
    WindSpeedRaw            string  `json:"wind_speed"`
    WindDirection           string  `json:"wind_direction"`
    AtmoOpacity             string  `json:"atmo_opacity"`
    Sunrise                 string  `json:"sunrise"`
    Sunset                  string  `json:"sunset"`
    LocalUVIrradianceIndex  string  `json:"local_uv_irradiance_index"`
    MinGTSTemp              string  `json:"min_gts_temp"` // Игнорируем
    MaxGTSTemp              string  `json:"max_gts_temp"` // Игнорируем
}

// FetchAllData — загружает весь архив
func FetchAllData() ([]models.Weather, error) {
    url := "http://cab.inta-csic.es/rems/wp-content/plugins/marsweather-widget/api.php"
    resp, err := http.Get(url)
    if err != nil {
        return nil, fmt.Errorf("failed to fetch data: %w", err)
    }
    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, fmt.Errorf("failed to read body: %w", err)
    }

    var rawData []RawWeather
    if err := json.Unmarshal(body, &rawData); err != nil {
        return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
    }

    var weathers []models.Weather
    for _, raw := range rawData {
        sol, _ := strconv.Atoi(raw.Sol)
        ls, _ := strconv.ParseFloat(raw.Ls, 64)
        minTemp, _ := strconv.ParseFloat(raw.MinTemp, 64)
        maxTemp, _ := strconv.ParseFloat(raw.MaxTemp, 64)
        pressure, _ := strconv.ParseFloat(raw.Pressure, 64)

        var windSpeed *float64
        if raw.WindSpeedRaw != "--" {
            if ws, err := strconv.ParseFloat(raw.WindSpeedRaw, 64); err == nil {
                windSpeed = &ws
            }
        }

        w := models.Weather{
            Sol:             sol,
            TerrestrialDate: raw.TerrestrialDate,
            Ls:              ls,
            Season:          raw.Season,
            MinTemp:         minTemp,
            MaxTemp:         maxTemp,
            Pressure:        pressure,
            WindSpeed:       windSpeed,
            WindDirection:   raw.WindDirection,
            Sunrise:         raw.Sunrise,  // Может быть "--", обработаем в stats
            Sunset:          raw.Sunset,   // Может быть "--"
            AtmoOpacity:     raw.AtmoOpacity,
        }
        weathers = append(weathers, w)
    }

    return weathers, nil
}