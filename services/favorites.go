package services

import (
	"encoding/json"
	"os"

	"cryptodex/models"
)

const favoritesFile = "data/favorites.json"

// Récupérer les favoris
func GetFavorites() ([]models.Favorite, error) {
	var favorites []models.Favorite

	file, err := os.ReadFile(favoritesFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []models.Favorite{}, nil
		}
		return nil, err
	}

	if len(file) == 0 {
		return []models.Favorite{}, nil
	}

	err = json.Unmarshal(file, &favorites)
	if err != nil {
		return nil, err
	}

	return favorites, nil
}

// Enregistrer les favoris
func SaveFavorites(favorites []models.Favorite) error {
	err := os.MkdirAll("data", 0755)
	if err != nil {
		return err
	}

	file, err := json.MarshalIndent(favorites, "", "    ")
	if err != nil {
		return err
	}

	return os.WriteFile(favoritesFile, file, 0644)
}

// Ajouter un favori
func AddFavorite(market string) error {
	favorites, err := GetFavorites()
	if err != nil {
		return err
	}

	for _, favorite := range favorites {
		if favorite.Market == market {
			return nil
		}
	}

	favorites = append(favorites, models.Favorite{
		Market: market,
	})

	return SaveFavorites(favorites)
}

// Supprimer un favori
func RemoveFavorite(market string) error {
	favorites, err := GetFavorites()
	if err != nil {
		return err
	}

	var newFavorites []models.Favorite

	for _, favorite := range favorites {
		if favorite.Market != market {
			newFavorites = append(newFavorites, favorite)
		}
	}

	return SaveFavorites(newFavorites)
}
