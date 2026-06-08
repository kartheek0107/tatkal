package engine

import (
	"encoding/json"
	"fmt"
	"os"
)

// Passenger holds one traveler's details.
type Passenger struct {
	Name   string `json:"name"`
	Age    int    `json:"age"`
	Gender string `json:"gender"` // M / F
	Berth  string `json:"berth"`  // LB, MB, UB, SL, SU
}

// BookingConfig carries every parameter the automation needs.
type BookingConfig struct {
	// --- credentials ---
	Username string `json:"username"`
	Password string `json:"password"`

	// --- journey ---
	FromStation string `json:"from"`         // station code, e.g. "NDLS"
	FromDisplay string `json:"from_display"` // display name, e.g. "NEW DELHI"
	ToStation   string `json:"to"`           // station code, e.g. "WL"
	ToDisplay   string `json:"to_display"`   // display name, e.g. "WARANGAL"
	JourneyDate string `json:"date"`         // DD-MM-YYYY
	TrainNo     string `json:"train_no"`     // e.g. "12644"
	TrainName   string `json:"train_name"`   // e.g. "SWN JAYNTI EXP"
	Class       string `json:"class"`        // SL, 3A, 2A, 1A, CC
	Quota       string `json:"quota"`        // GENERAL, TATKAL, PREMIUM TATKAL

	// --- passengers ---
	Passengers           []Passenger `json:"passengers"`
	AutoSelectPassengers bool        `json:"auto_select_passengers"` // use saved-passenger popup

	// --- payment ---
	PaymentMethod string `json:"payment_method"` // UPI, DEBIT, CREDIT
}

// LoadConfig reads a BookingConfig from a JSON file.
func LoadConfig(path string) (BookingConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return BookingConfig{}, fmt.Errorf("read config %s: %w", path, err)
	}

	var cfg BookingConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return BookingConfig{}, fmt.Errorf("parse config %s: %w", path, err)
	}

	// Minimal validation
	if cfg.Username == "" || cfg.Password == "" {
		return BookingConfig{}, fmt.Errorf("username and password are required in %s", path)
	}
	if cfg.FromStation == "" || cfg.ToStation == "" {
		return BookingConfig{}, fmt.Errorf("from and to stations are required in %s", path)
	}
	if cfg.JourneyDate == "" {
		return BookingConfig{}, fmt.Errorf("journey date is required in %s", path)
	}
	if cfg.TrainNo == "" {
		return BookingConfig{}, fmt.Errorf("train number is required in %s", path)
	}

	// Defaults
	if cfg.Class == "" {
		cfg.Class = "SL"
	}
	if cfg.Quota == "" {
		cfg.Quota = "GENERAL"
	}
	if cfg.PaymentMethod == "" {
		cfg.PaymentMethod = "UPI"
	}

	return cfg, nil
}
