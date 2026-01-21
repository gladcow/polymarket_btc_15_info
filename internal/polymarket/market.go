package polymarket

import (
	"encoding/json"
	"fmt"
	"net/http"
	"polymarket_btc_15_info/internal/models"
	"time"
)

type Market struct {
	id             string
	gammaBaseUrl   string
	clobApiBaseUrl string
	upTokenId      string
	downTokenId    string
}

func NewMarket(gammaBaseUrl string, clobApiBaseUrl string, slug string) (*Market, error) {
	id, upTokenId, downTokenId, err := getInfo(gammaBaseUrl, slug)
	if err != nil {
		return nil, err
	}
	return &Market{
		gammaBaseUrl:   gammaBaseUrl,
		clobApiBaseUrl: clobApiBaseUrl,
		id:             id,
		upTokenId:      upTokenId,
		downTokenId:    downTokenId,
	}, nil
}

type Position struct {
	Price float64 `json:"price"`
	Size  float64 `json:"size"`
}

type Prices struct {
	SellOrders []Position `json:"bids"`
	BuyOrders  []Position `json:"asks"`
}

func (m *Market) GetUpPrices() (*Prices, error) {
	url := fmt.Sprint("%s/book?token_id=%s", m.clobApiBaseUrl, m.upTokenId)
	return getOrderBook(url)
}

func (m *Market) GetDownPrices() (*Prices, error) {
	url := fmt.Sprint("%s/book?token_id=%s", m.clobApiBaseUrl, m.downTokenId)
	return getOrderBook(url)
}

func (m *Market) Resolved() (bool, uint8, error) {
	return false, 0, nil
}

func (m *Market) Info() (*models.MarketInfo, error) {
	resolved, winner, err := m.Resolved()
	if err != nil {
		return nil, err
	}
	if winner != 0 && winner != 1 {
		return nil, fmt.Errorf("invalid winner: %d", winner)
	}
	return &models.MarketInfo{
		Id:       m.id,
		Resolved: resolved,
	}, nil
}

type TokenInfo struct {
	TokenId string `json:"token_id"`
}
type InfoResponse struct {
	ConditionId string      `json:"conditionId"`
	Tokens      []TokenInfo `json:"tokens"`
}

func getInfo(gammaBaseUrl string, slug string) (string, string, string, error) {
	url := fmt.Sprint("%s/markets?slug=%s", gammaBaseUrl, slug)
	client := &http.Client{
		Timeout: 4 * time.Second,
	}
	resp, err := client.Get(url)
	if err != nil {
		return "", "", "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}
	// Response is an array with one object, extract conditionId from it
	var data []InfoResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", "", "", err
	}
	if len(data) < 1 {
		return "", "", "", fmt.Errorf("no market condition id found")
	}
	if len(data[0].Tokens) < 2 {
		return "", "", "", fmt.Errorf("no market tokens found")
	}
	return data[0].ConditionId, data[0].Tokens[0].TokenId, data[0].Tokens[1].TokenId, nil
}

func getOrderBook(url string) (*Prices, error) {
	client := &http.Client{
		Timeout: 4 * time.Second,
	}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}
	var res Prices
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}
	return &res, nil
}
