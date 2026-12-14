<<<<<<< HEAD
# projet-DataDex
=======
# CryptoDex

Dashboard de cryptomonnaies connecté à l'API publique Bithumb.

## Lancer le projet

1. Installer Go.
2. Depuis le dossier `CryptoDex`, lancer :

```powershell
go run .
```

3. Ouvrir http://localhost:8080

Le serveur Go sert le site depuis `static/` et expose les routes JSON suivantes :

- `GET /api/markets` : liste des marchés.
- `GET /api/ticker?market=KRW-BTC` : prix et statistiques d'un marché.
- `GET /api/candles?market=KRW-BTC&count=30` : historique journalier.
- `GET /api/recherche?q=bitcoin` : recherche par nom anglais ou symbole.
- `GET /api/favorites` : liste des favoris.
- `POST /api/favorites` : ajouter un favori avec le JSON `{"market":"KRW-BTC"}`.
- `DELETE /api/favorites?market=KRW-BTC` : supprimer un favori.

Les favoris sont enregistrés dans `data/favorites.json`.

## API utilisée

Bithumb : https://api.bithumb.com

Le dashboard charge les marchés KRW et actualise les données périodiquement.
Les transactions et les montants de portefeuille personnels ne sont pas fournis par cette API et ne sont donc pas simulés.
>>>>>>>
Réalisé Par Rayane Toure et Mathys Durand 