package main

import (
	"log"
	"net/http"

	"cryptodex/handlers"
)

func main() {
	// Routes des cryptomonnaies
	http.HandleFunc("/api/markets", handlers.MarketsHandler)
	http.HandleFunc("/api/ticker", handlers.TickerHandler)
	http.HandleFunc("/api/candles", handlers.CandlesHandler)
	http.HandleFunc("/api/recherche", handlers.RechercheHandler)
	// Routes des favoris
	http.HandleFunc("/api/favorites", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.FavoritesHandler(w, r)

		case http.MethodPost:
			handlers.AddFavoriteHandler(w, r)

		case http.MethodDelete:
			handlers.RemoveFavoriteHandler(w, r)

		default:
			http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		}
	})

	// Servir le site HTML et CSS depuis le dossier static
	http.Handle("/", http.FileServer(http.Dir("./static")))

	// Démarrage du serveur
	log.Println("CryptoDex démarre sur http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
