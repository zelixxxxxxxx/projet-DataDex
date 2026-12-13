package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const baseURL = "https://api.bithumb.com"

// Structure pour récupérer les marchés
type BithumbMarket struct {
	Market      string `json:"market"`
	KoreanName  string `json:"korean_name"`
	EnglishName string `json:"english_name"`
}

// Structure pour récupérer les prix
type BithumbTicker struct {
	Market            string  `json:"market"`
	TradePrice        float64 `json:"trade_price"`
	SignedChangeRate  float64 `json:"signed_change_rate"`
	AccTradeVolume24h float64 `json:"acc_trade_volume_24h"`
}

// Structure pour récupérer l'historique
type BithumbCandle struct {
	Market               string  `json:"market"`
	CandleDateTimeUTC    string  `json:"candle_date_time_utc"`
	OpeningPrice         float64 `json:"opening_price"`
	HighPrice            float64 `json:"high_price"`
	LowPrice             float64 `json:"low_price"`
	TradePrice           float64 `json:"trade_price"`
	CandleAccTradeVolume float64 `json:"candle_acc_trade_volume"`
}

// Récupérer la liste des cryptomonnaies
func GetMarkets() ([]BithumbMarket, error) {
	apiURL := baseURL + "/v1/market/all?isDetails=false"

	client := http.Client{
		Timeout: 10 * time.Second,
	}

	response, err := client.Get(apiURL)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("erreur API Bithumb : %s", response.Status)
	}

	var markets []BithumbMarket

	err = json.NewDecoder(response.Body).Decode(&markets)
	if err != nil {
		return nil, err
	}

	return markets, nil
}

// Récupérer les prix d'une cryptomonnaie
func GetTicker(market string) ([]BithumbTicker, error) {
	apiURL := baseURL + "/v1/ticker?markets=" + url.QueryEscape(market)

	client := http.Client{
		Timeout: 10 * time.Second,
	}

	response, err := client.Get(apiURL)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("erreur API Bithumb : %s", response.Status)
	}

	var tickers []BithumbTicker

	err = json.NewDecoder(response.Body).Decode(&tickers)
	if err != nil {
		return nil, err
	}

	return tickers, nil
}

// Récupérer l'historique des prix
func GetCandles(market string, count int) ([]BithumbCandle, error) {
	apiURL := fmt.Sprintf(
		"%s/v1/candles/days?market=%s&count=%d",
		baseURL,
		url.QueryEscape(market),
		count,
	)

	client := http.Client{
		Timeout: 10 * time.Second,
	}

	response, err := client.Get(apiURL)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("erreur API Bithumb : %s", response.Status)
	}

	var candles []BithumbCandle

	err = json.NewDecoder(response.Body).Decode(&candles)
	if err != nil {
		return nil, err
	}

	return candles, nil
}

// Rechercher une cryptomonnaie par nom ou symbole
func SearchMarkets(query string) ([]BithumbMarket, error) {
	markets, err := GetMarkets()
	if err != nil {
		return nil, err
	}

	query = strings.ToLower(strings.TrimSpace(query))

	var results []BithumbMarket

	for _, market := range markets {
		name := strings.ToLower(market.EnglishName)
		symbol := strings.ToLower(market.Market)

		if strings.Contains(name, query) ||
			strings.Contains(symbol, query) {
			results = append(results, market)
		}
	}

	return results, nil
}

// Rechercher une cryptomonnaie par son nom ou son symbole
func RechercherMarches(recherche string) ([]BithumbMarket, error) {
	marches, err := GetMarkets()
	if err != nil {
		return nil, err
	}

	recherche = strings.ToLower(strings.TrimSpace(recherche))

	if recherche == "" {
		return []BithumbMarket{}, nil
	}

	var resultats []BithumbMarket

	for _, marche := range marches {
		nom := strings.ToLower(marche.EnglishName)
		symbole := strings.ToLower(marche.Market)

		if strings.Contains(nom, recherche) || strings.Contains(symbole, recherche) {
			resultats = append(resultats, marche)
		}
	}

	return resultats, nil
}
