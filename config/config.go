package config

import (
	"encoding/json"
	"os"
)

type TGCreds struct {
	TgAPIKey  string `json:"tgAPIkey"`
	TgChannel string `json:"tgChannel"`
}

type SearchConfig struct {
	Model      string `json:"model"`
	FuelType   string `json:"fuelType"`
	YearMin    int    `json:"yearMin"`
	YearMax    int    `json:"yearMax"`
	PriceMin   int    `json:"priceMin"`
	PriceMax   int    `json:"priceMax"`
	MileageMin int    `json:"mileageMin"`
	MileageMax int    `json:"mileageMax"`
	Facility   string `json:"facility"`
	Toggles    string `json:"toggles"`
}

type Config struct {
	Telegram TGCreds      `json:"Telegram"`
	Search   SearchConfig `json:"Search"`
}

var Loaded Config

func LoadConfig(filepath string) (Config, error) {
	var c Config

	data, err := os.ReadFile(filepath)
	if err != nil {
		return Config{}, err
	}

	err = json.Unmarshal(data, &c)
	if err != nil {
		return Config{}, err
	}

	Loaded = c

	return c, nil
}
