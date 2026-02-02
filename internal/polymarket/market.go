package polymarket

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"polymarket_btc_15_info/internal/logger"
	"polymarket_btc_15_info/internal/models"

	"go.uber.org/zap"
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

func (m *MarketSource) GetPrices(tokenId string) (*Prices, error) {
	url := fmt.Sprintf("%s/book?token_id=%s", m.clobApiBaseUrl, tokenId)
	logger.Log.Debug("fetching order book", zap.String("token_id", tokenId), zap.String("url", url))
	return getOrderBook(url)
}

func (m *MarketSource) Resolved(conditionId string) (bool, uint8, error) {
	logger.Log.Debug("checking market resolution", zap.String("condition_id", conditionId))
	graphqlQuery := fmt.Sprintf(`query { condition(id: "%s") { id positionIds payoutNumerators payoutDenominator } }`, conditionId)
	payload, err := json.Marshal(map[string]string{"query": graphqlQuery})
	if err != nil {
		logger.Log.Warn("failed to build graphQL request", zap.Error(err))
		return false, 0, err
	}
	client := &http.Client{
		//Timeout: 10 * time.Second,
	}
	resp, err := client.Post(m.graphQLUrl, "application/json",
		strings.NewReader(string(payload)))
	if err != nil {
		logger.Log.Warn("failed to call graphQL", zap.Error(err))
		return false, 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		logger.Log.Warn("graphQL response non-200", zap.Int("status_code", resp.StatusCode), zap.String("status", resp.Status))
		return false, 0, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	reply := struct {
		Body struct {
			Data struct {
				Condition struct {
					PayoutNumerators  []uint `json:"payoutNumerators"`
					PayoutDenominator uint   `json:"payoutDenominator"`
				} `json:"condition"`
			} `json:"data"`
		} `json:"body"`
	}{}
	if err := json.NewDecoder(resp.Body).Decode(&reply); err != nil {
		logger.Log.Warn("failed to decode graphQL response", zap.Error(err))
		return false, 0, err
	}
	for idx, numerator := range reply.Body.Data.Condition.PayoutNumerators {
		if numerator == reply.Body.Data.Condition.PayoutDenominator {
			logger.Log.Info("market resolved", zap.String("condition_id", conditionId), zap.Uint("winner_index", uint(idx)))
			return true, uint8(idx), nil
		}
	}
	return false, 0, nil
}

func (m *MarketSource) Info(slotStart time.Time) (*models.MarketInfo, error) {
	slug := getMarketSlug(slotStart)
	logger.Log.Debug("fetching market info", zap.Time("slot_start", slotStart), zap.String("slug", slug))
	conditionId, upTokenId, downTokenId, err := getInfo(m.gammaBaseUrl, slug)
	if err != nil {
		logger.Log.Warn("failed to fetch market info", zap.String("slug", slug), zap.Error(err))
		return nil, err
	}
	resolved, winner, err := m.Resolved(conditionId)
	if err != nil {
		logger.Log.Warn("failed to check market resolution", zap.String("condition_id", conditionId), zap.Error(err))
		return nil, err
	}
	if winner != 0 && winner != 1 {
		logger.Log.Warn("invalid winner index", zap.Uint8("winner", winner), zap.String("condition_id", conditionId))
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
	ConditionId string `json:"conditionId"`
	Tokens      string `json:"clobTokenIds"`
}

func getInfo(gammaBaseUrl string, slug string) (string, string, string, error) {
	url := fmt.Sprintf("%s/markets?slug=%s", gammaBaseUrl, slug)
	logger.Log.Info("fetching market info from gamma", zap.String("slug", slug), zap.String("url", url))
	client := &http.Client{
		//Timeout: 10 * time.Second,
	}
	resp, err := client.Get(url)
	if err != nil {
		logger.Log.Warn("gamma request failed", zap.String("url", url), zap.Error(err))
		return "", "", "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		logger.Log.Warn("gamma response non-200", zap.Int("status_code", resp.StatusCode), zap.String("status", resp.Status))
		return "", "", "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}
	// Response is an array with one object, extract conditionId from it
	var data []InfoResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		logger.Log.Warn("failed to decode gamma response", zap.String("url", url), zap.Error(err))
		return "", "", "", err
	}
	if len(data) < 1 {
		logger.Log.Warn("gamma response missing market info", zap.String("slug", slug))
		return "", "", "", fmt.Errorf("no market condition id found")
	}
	logger.Log.Info("Tokens:", zap.String("tokens", data[0].Tokens))
	var tokens []string
	if err := json.NewDecoder(strings.NewReader(data[0].Tokens)).Decode(&tokens); err != nil {
		logger.Log.Warn("failed to decode gamma response", zap.String("url", url), zap.Error(err))
		return "", "", "", err
	}
	if len(tokens) != 2 {
		logger.Log.Warn("gamma response missing tokens", zap.String("slug", slug))
		return "", "", "", fmt.Errorf("no market tokens found")
	}
	return data[0].ConditionId, tokens[0], tokens[1], nil
}

type Position struct {
	Price float64 `json:"price"`
	Size  float64 `json:"size"`
}

type Prices struct {
	SellOrders []Position `json:"bids"`
	BuyOrders  []Position `json:"asks"`
}

func getOrderBook(url string) (*Prices, error) {
	logger.Log.Debug("fetching order book data", zap.String("url", url))
	client := &http.Client{
		//Timeout: 10 * time.Second,
	}
	resp, err := client.Get(url)
	if err != nil {
		logger.Log.Warn("order book request failed", zap.String("url", url), zap.Error(err))
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		logger.Log.Warn("order book response non-200", zap.Int("status_code", resp.StatusCode), zap.String("status", resp.Status))
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}
	var res struct {
		Body Prices `json:"body"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		logger.Log.Warn("failed to decode order book", zap.String("url", url), zap.Error(err))
		return nil, err
	}
	return &res.Body, nil
}
