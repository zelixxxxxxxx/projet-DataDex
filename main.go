package main

import (
	"log"
	"net/http"

	"cryptodex/handlers"
)

func main() {
	// Routes de l'API
	http.HandleFunc("/api/markets", handlers.MarketsHandler)
	http.HandleFunc("/api/ticker", handlers.TickerHandler)
	http.HandleFunc("/api/candles", handlers.CandlesHandler)

	// Démarrage du serveur
	log.Println("CryptoDex démarre sur http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
