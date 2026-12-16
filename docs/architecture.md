# Architecture de FastRacker

FastRacker est une application web Go sans framework. Le serveur lit les quatre
ressources JSON de Groupie Tracker, les conserve dans un cache en mémoire et rend les
pages avec `html/template`. Le navigateur utilise quelques scripts JavaScript natifs
pour la recherche, les filtres et la carte.

## Parcours des données

```text
API Groupie Tracker
        |
internal/API/client.go       Requêtes HTTP et décodage JSON
        |
internal/store/store.go      Cache partagé et assemblage par identifiant
        |
internal/handlers/           Routes, validation et rendu des pages
        |
web/templates/ + web/static/ HTML, CSS, JavaScript et carte
```

Le client API utilise `GROUPIE_TRACKER_API` lorsqu'elle est définie, sinon l'URL
officielle. Le store met les données en cache pendant dix minutes. En cas d'échec
de chargement, il fournit les données de démonstration intégrées au store.

## Organisation

- `main.go` configure le routeur HTTP, les fichiers statiques et les middlewares.
- `internal/API/` contient le client HTTP et les modèles JSON.
- `internal/store/` garde les données partagées et construit la vue d'un artiste.
- `internal/search/` et `internal/filter/` contiennent la logique de recherche et de
  filtrage.
- `internal/geocode/` convertit les lieux en coordonnées et met en cache les résultats.
- `internal/handlers/` traite les pages et les routes JSON.
- `internal/middleware/` journalise les requêtes et protège le serveur des paniques.
- `web/templates/` contient les pages Go HTML; `web/static/` contient les styles,
  scripts et autres ressources statiques.
- `docs/essentiel.md` est une fiche de révision des notions utilisées dans le projet.

Les templates `partials/` vides ont été retirés : les pages actuelles définissent leurs
éléments dans `index.html` et ne les chargeaient pas.

## Routes

| Route | Rôle |
| --- | --- |
| `/` | Catalogue, recherche et filtres |
| `/artist?id=<id>` | Détails, concerts et carte d'un artiste |
| `/api/search?q=<texte>` | Suggestions de recherche en JSON |
| `/api/filter?<paramètres>` | Artistes correspondant aux filtres en JSON |
| `/api/geo?id=<id>` | Coordonnées géographiques en JSON |
| `/health` | Vérification de l'état du serveur |

Les scripts `search.js`, `filters.js` et `map.js` appellent les routes `/api/*` avec
`fetch` et mettent à jour les éléments correspondants de la page.