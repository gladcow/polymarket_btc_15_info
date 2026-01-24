package main

import (
	"polymarket_btc_15_info/internal/config"
	"polymarket_btc_15_info/internal/models"
	"polymarket_btc_15_info/internal/storage"
)

func initStorage(config *config.Config) (storage.Storage, error) {
	var strg storage.Storage
	var err error
	if len(config.DatabaseDSN) > 0 {
		strg, err = storage.NewPgStorage(config.DatabaseDSN)
		if err != nil {
			return nil, err
		}
	} else {
		strg = storage.NewTestStorage([]models.MarketInfo{}, []models.MarketPrices{})
	}
	return strg, nil
}
