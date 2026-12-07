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

