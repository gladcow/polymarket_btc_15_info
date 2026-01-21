package models

type MarketInfo struct {
	Id          string
	Started     FixedTime
	Finished    FixedTime
	UpTokenId   string
	DownTokenId string
	Resolved    bool
	Winner      string
}
