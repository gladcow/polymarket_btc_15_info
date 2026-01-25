// Copyright 2025 gladcow
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package config

import (
	"log"
	"os"
	"polymarket_btc_15_info/internal/logger"
	"strings"
	"time"

	"go.uber.org/zap"
)

// default values
const (
	defaultGammaURL         = "https://gamma-api.polymarket.com"
	defaultClobApiURL       = "https://clob.polymarket.com"
	defaultGraphQLURL       = "https://api.goldsky.com/api/public/project_cl6mb8i9h0003e201j6li0diw/subgraphs/pnl-subgraph/0.0.14/gn"
	defaultRequestInterval  = 2 * time.Second
	defaultDashboardAddress = ":3030"
	defaultLogLevel         = "info"
)

type Config struct {
	GammaURL         string
	ClobApiURL       string
	GraphQLURL       string
	RequestInterval  time.Duration
	DashboardAddress string
	LogLevel         string
	DatabaseDSN      string
}

func LoadConfig() (*Config, error) {
	_ = loadEnvFile()

	config := &Config{
		GammaURL:         defaultGammaURL,
		ClobApiURL:       defaultClobApiURL,
		GraphQLURL:       defaultGraphQLURL,
		RequestInterval:  defaultRequestInterval,
		DashboardAddress: defaultDashboardAddress,
		LogLevel:         defaultLogLevel,
	}

	// Override with environment variables
	if gammaURL := os.Getenv("GAMMA_URL"); gammaURL != "" {
		config.GammaURL = gammaURL
	}

	if clobURL := os.Getenv("CLOB_URL"); clobURL != "" {
		config.ClobApiURL = clobURL
	}

	if graphQLURL := os.Getenv("GRAPHQL_URL"); graphQLURL != "" {
		config.GraphQLURL = graphQLURL
	}

	if requestIntervalStr := os.Getenv("REQUEST_INTERVAL"); requestIntervalStr != "" {
		if requestInterval, err := time.ParseDuration(requestIntervalStr); err == nil {
			config.RequestInterval = requestInterval
		}
	}

	if dashboardAddr := os.Getenv("DASHBOARD_ADDRESS"); dashboardAddr != "" {
		config.DashboardAddress = dashboardAddr
	}

	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		config.LogLevel = logLevel
	}

	if databaseDSN := os.Getenv("DATABASE_DSN"); databaseDSN != "" {
		config.DatabaseDSN = databaseDSN
	}

	logger.Log.Info("Config loaded", zap.String("GAMMA_URL", config.GammaURL),
		zap.String("CLOB_URL", config.ClobApiURL),
		zap.String("GRAPHQL_URL", config.GraphQLURL),
		zap.Duration("REQUEST_INTERVAL", config.RequestInterval),
	)

	return config, nil
}

// loadEnvFile attempts to load a .env file but doesn't fail if it's missing
func loadEnvFile() error {
	if !fileExists(".env") {
		return nil // not an error
	}

	content, err := os.ReadFile(".env")
	if err != nil {
		log.Printf("Warning: could not read .env file: %v", err)
		return nil
	}

	lines := string(content)
	for _, line := range strings.Split(lines, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		if err := os.Setenv(key, value); err != nil {
			log.Printf("Warning: error setting environment variable %s: %v", key, err)
		}
	}

	log.Println("Successfully loaded configuration from .env file")
	return nil
}

func fileExists(filename string) bool {
	info, err := os.Stat(filename)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}
