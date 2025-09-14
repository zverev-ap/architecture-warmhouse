package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"time"
)

type TemperatureResponse struct {
	Value       float64   `json:"value"`
	Unit        string    `json:"unit"`
	Timestamp   time.Time `json:"timestamp"`
	Location    string    `json:"location"`
	Status      string    `json:"status"`
	SensorID    string    `json:"sensor_id"`
	SensorType  string    `json:"sensor_type"`
	Description string    `json:"description"`
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/temperature", func(w http.ResponseWriter, r *http.Request) {
		location := r.URL.Query().Get("location")
		sensorID := r.URL.Query().Get("sensorId")

		location, sensorID = normalizeLocationAndSensorID(location, sensorID)
		respondWithRandomTemperature(w, location, sensorID)
	})

	// path: /temperature/{id}
	mux.HandleFunc("/temperature/", func(w http.ResponseWriter, r *http.Request) {
		parts := splitPath(r.URL.Path)
		if len(parts) != 2 {
			http.NotFound(w, r)
			return
		}
		sensorID := parts[1]

		location, _ := normalizeLocationAndSensorID("", sensorID)
		respondWithRandomTemperature(w, location, sensorID)
	})

	addr := getEnv("PORT", ":8081")
	srv := &http.Server{Addr: addr, Handler: mux}

	log.Printf("temperature-api listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

func respondWithRandomTemperature(w http.ResponseWriter, location, sensorID string) {
	w.Header().Set("Content-Type", "application/json")

	rand.Seed(time.Now().UnixNano())
	// Generate a temperature between -10.0 and 35.0
	value := -10 + rand.Float64()*45

	status := "ok"
	if rand.Intn(100) < 5 {
		status = "unavailable"
	}

	resp := TemperatureResponse{
		Value:       roundTo(value, 2),
		Unit:        "°C",
		Timestamp:   time.Now().UTC(),
		Location:    location,
		Status:      status,
		SensorID:    sensorID,
		SensorType:  "temperature",
		Description: "Simulated temperature reading",
	}

	_ = json.NewEncoder(w).Encode(resp)
}

func normalizeLocationAndSensorID(location, sensorID string) (string, string) {
	if location == "" {
		switch sensorID {
		case "1":
			location = "Living Room"
		case "2":
			location = "Bedroom"
		case "3":
			location = "Kitchen"
		case "":
		default:
			location = "Unknown"
		}
	}

	if sensorID == "" {
		switch location {
		case "Living Room":
			sensorID = "1"
		case "Bedroom":
			sensorID = "2"
		case "Kitchen":
			sensorID = "3"
		case "Unknown", "":
			sensorID = "0"
		default:
			// hash-like stable mapping for any custom location
			sensorID = stableIDFromString(location)
		}
	}

	return location, sensorID
}

func stableIDFromString(s string) string {
	var sum int
	for _, r := range s {
		sum += int(r)
	}
	return strconv.Itoa(100 + (sum % 900))
}

func roundTo(v float64, precision int) float64 {
	p := mathPow10(precision)
	return float64(int(v*p+0.5)) / p
}

func mathPow10(n int) float64 {
	v := 1.0
	for i := 0; i < n; i++ {
		v *= 10
	}
	return v
}

func splitPath(p string) []string {
	if len(p) > 0 && p[0] == '/' {
		p = p[1:]
	}
	parts := []string{}
	start := 0
	for i := 0; i < len(p); i++ {
		if p[i] == '/' {
			if i > start {
				parts = append(parts, p[start:i])
			}
			start = i + 1
		}
	}
	if start <= len(p)-1 {
		parts = append(parts, p[start:])
	}
	return parts
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
