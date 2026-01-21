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

package polymarket

import (
	"context"
	"log"
	"time"
)

type Service struct {
	requestInterval time.Duration
}

func NewService(
	interval time.Duration,
) (*Service, error) {
	return &Service{
		requestInterval: interval,
	}, nil
}

func (s *Service) Start(ctx context.Context) error {
	ticker := time.NewTicker(s.requestInterval)
	defer ticker.Stop()
	if err := s.request(ctx); err != nil {
		log.Printf("Request failed: %v", err)
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := s.request(ctx); err != nil {
				log.Printf("Request failed: %v", err)
			}
		}
	}
}

func (s *Service) Close() {
}

func (s *Service) request(ctx context.Context) error {
	return nil
}
