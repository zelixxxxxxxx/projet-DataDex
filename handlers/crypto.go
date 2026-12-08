package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"cryptodex/services"
)

// Envoyer une réponse au format JSON
func sendJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// Récupérer la liste des cryptomonnaies
func MarketsHandler(w http.ResponseWriter, r *http.Request) {
	markets, err := services.GetMarkets()
	if err != nil {
		http.Error(w, "Impossible de récupérer les marchés", http.StatusInternalServerError)
		return
	}

	sendJSON(w, markets)
}
// Récupérer le prix d'une cryptomonnaie
func TickerHandler(w http.ResponseWriter, r *http.Request) {
	market := r.URL.Query().Get("market")

	if market == "" {
		http.Error(w, "Le marché est obligatoire", http.StatusBadRequest)
		return
	}

	tickers, err := services.GetTicker(market)
	if err != nil {
		http.Error(w, "Impossible de récupérer le prix", http.StatusInternalServerError)
		return
	}

	sendJSON(w, tickers)
}

// Récupérer l'historique des prix
func CandlesHandler(w http.ResponseWriter, r *http.Request) {
	market := r.URL.Query().Get("market")

	if market == "" {
		http.Error(w, "Le marché est obligatoire", http.StatusBadRequest)
		return
	}

	count := 30

	if r.URL.Query().Get("count") != "" {
		value, err := strconv.Atoi(r.URL.Query().Get("count"))
		if err != nil || value <= 0 {
			http.Error(w, "Le nombre de bougies doit être positif", http.StatusBadRequest)
			return
		}
		count = value
	}

	candles, err := services.GetCandles(market, count)
	if err != nil {
		http.Error(w, "Impossible de récupérer l'historique", http.StatusInternalServerError)
		return
	}

	sendJSON(w, candles)
}

