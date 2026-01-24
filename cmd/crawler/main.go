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

package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"polymarket_btc_15_info/internal/config"
	"polymarket_btc_15_info/internal/logger"
	"polymarket_btc_15_info/internal/polymarket"
	"syscall"

	"go.uber.org/zap"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	err = logger.Initialize(cfg.LogLevel)
	if err != nil {
		log.Fatal(err)
	}

	storage, err := initStorage(cfg)
	if err != nil {
		logger.Log.Fatal("failed to init storage", zap.Error(err))
	}
	defer func() {
		err := storage.Close()
		if err != nil {
			logger.Log.Warn("failed to close storage", zap.Error(err))
		}
	}()

	marketSource, err := polymarket.NewMarketSource(cfg.GammaURL, cfg.ClobApiURL, cfg.GraphQLURL)
	if err != nil {
		logger.Log.Fatal("failed to create market source", zap.Error(err))
	}

	service, err := polymarket.NewService(
		cfg.RequestInterval, marketSource, storage,
	)
	if err != nil {
		log.Fatalf("Failed to create polymarket service: %v", err)
	}
	defer service.Close()

	errChan := make(chan error, 1) // err chan for service errors

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	log.Printf("Starting polymarket service")

	go func() {
		if err := service.Start(ctx); err != nil {
			errChan <- err
		}
	}()

	for {
		select {
		case sig := <-sigChan:
			log.Printf("Received signal: %v", sig)
			log.Println("Gracefully shutting down...")
			service.Close()
			return
		case err := <-errChan:
			log.Printf("Service error: %v", err)
			os.Exit(1)
		case <-ctx.Done():
			log.Println("Context cancelled, shutting down...")
			return
		}
	}
}
