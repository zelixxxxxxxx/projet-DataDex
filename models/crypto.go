package models

type Crypto struct {
	Market            string  `json:"market"`
	Name              string  `json:"name"`
	TradePrice        float64 `json:"trade_price"`
	SignedChangeRate  float64 `json:"signed_change_rate"`
	AccTradeVolume24h float64 `json:"acc_trade_volume_24h"`
}
type Favorite struct {
	Market string `json:"market"`
}
