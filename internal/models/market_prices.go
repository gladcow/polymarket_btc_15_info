package models

type MarketPrices struct {
	Id                uint64
	MarketId          string
	QueryTime         FixedTime
	BestUpSellPrice   float64
	BestUpSellSize    float64
	BestUpBuyPrice    float64
	BestUpBuySize     float64
	BestDownSellPrice float64
	BestDownSellSize  float64
	BestDownBuyPrice  float64
	BestDownBuySize   float64
}
