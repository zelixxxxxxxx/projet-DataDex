package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"cryptodex/models"
	"cryptodex/services"
)

// Envoyer une réponse au format JSON
func sendJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		http.Error(w, "Erreur lors de la création du JSON", http.StatusInternalServerError)
	}
}

// Récupérer la liste des favoris
func FavoritesHandler(w http.ResponseWriter, r *http.Request) {
	favorites, err := services.GetFavorites()
	if err != nil {
		http.Error(w, "Impossible de récupérer les favoris", http.StatusInternalServerError)
		return
	}

	sendJSON(w, favorites)
}

// Ajouter un favori
func AddFavoriteHandler(w http.ResponseWriter, r *http.Request) {
	var favorite models.Favorite

	err := json.NewDecoder(r.Body).Decode(&favorite)
	if err != nil || favorite.Market == "" {
		http.Error(w, "Marché invalide", http.StatusBadRequest)
		return
	}

	err = services.AddFavorite(favorite.Market)
	if err != nil {
		http.Error(w, "Impossible d'ajouter le favori", http.StatusInternalServerError)
		return
	}

	sendJSON(w, map[string]string{
		"message": "Favori ajouté",
	})
}

// Supprimer un favori
func RemoveFavoriteHandler(w http.ResponseWriter, r *http.Request) {
	market := r.URL.Query().Get("market")

	if market == "" {
		http.Error(w, "Marché obligatoire", http.StatusBadRequest)
		return
	}

	err := services.RemoveFavorite(market)
	if err != nil {
		http.Error(w, "Impossible de supprimer le favori", http.StatusInternalServerError)
		return
	}

	sendJSON(w, map[string]string{
		"message": "Favori supprimé",
	})
}

// Récupérer les marchés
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

// Rechercher des cryptomonnaies
func RechercheHandler(w http.ResponseWriter, r *http.Request) {
	recherche := r.URL.Query().Get("q")

	if recherche == "" {
		http.Error(w, "Le terme de recherche est obligatoire", http.StatusBadRequest)
		return
	}

	resultats, err := services.RechercherMarches(recherche)
	if err != nil {
		http.Error(w, "Impossible d'effectuer la recherche", http.StatusInternalServerError)
		return
	}

	sendJSON(w, resultats)
}
