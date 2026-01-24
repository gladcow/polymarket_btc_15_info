package polymarket

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"polymarket_btc_15_info/internal/models"
)

type MarketSource struct {
	gammaBaseUrl   string
	clobApiBaseUrl string
	graphQLUrl     string
}

func NewMarketSource(gammaBaseUrl string, clobApiBaseUrl string, graphQLUrl string) (*MarketSource, error) {
	return &MarketSource{
		gammaBaseUrl:   gammaBaseUrl,
		clobApiBaseUrl: clobApiBaseUrl,
		graphQLUrl:     graphQLUrl,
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

func (m *MarketSource) GetPrices(tokenId string) (*Prices, error) {
	url := fmt.Sprint("%s/book?token_id=%s", m.clobApiBaseUrl, tokenId)
	return getOrderBook(url)
}

func (m *MarketSource) Resolved(conditionId string) (bool, uint8, error) {
	query := fmt.Sprintf(`{
		"query":{
		  condition(id:"%s"){
			id
			positionIds
			payoutNumerators
			payoutDenominator
		  }
		} 
	}`, conditionId)
	client := &http.Client{
		Timeout: 4 * time.Second,
	}
	resp, err := client.Post(m.graphQLUrl, "application/json",
		strings.NewReader(query))
	if err != nil {
		return false, 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, 0, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	reply := struct {
		Data struct {
			Condition struct {
				PayoutNumerators  []uint `json:"payoutNumerators"`
				PayoutDenominator uint   `json:"payoutDenominator"`
			} `json:"condition"`
		} `json:"data"`
	}{}
	if err := json.NewDecoder(resp.Body).Decode(&reply); err != nil {
		return false, 0, err
	}
	for idx, numerator := range reply.Data.Condition.PayoutNumerators {
		if numerator == reply.Data.Condition.PayoutDenominator {
			return true, uint8(idx), nil
		}
	}
	return false, 0, nil
}

func (m *MarketSource) Info(slotStart time.Time) (*models.MarketInfo, error) {
	slug := getMarketSlug(slotStart)
	conditionId, upTokenId, downTokenId, err := getInfo(m.clobApiBaseUrl, slug)
	if err != nil {
		return nil, err
	}
	resolved, winner, err := m.Resolved(conditionId)
	if err != nil {
		return nil, err
	}
	if winner != 0 && winner != 1 {
		return nil, fmt.Errorf("invalid winner: %d", winner)
	}
	var winnerId string
	if winner == 0 {
		winnerId = upTokenId
	} else {
		winnerId = downTokenId
	}
	return &models.MarketInfo{
		Id:          conditionId,
		Started:     models.FixedTime(slotStart),
		Finished:    models.FixedTime(slotStart.Add(15 * time.Minute)),
		UpTokenId:   upTokenId,
		DownTokenId: downTokenId,
		Resolved:    resolved,
		Winner:      winnerId,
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
