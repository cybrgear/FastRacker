<p align="center"><strong>FastRacker</strong> — Groupie Tracker</p>

# FastRacker

Application Go qui récupère les quatre ressources de l'API Groupie Tracker, les fusionne
et les présente dans une interface responsive sombre, futuriste et vitrée.
La recherche, les filtres et la géolocalisation permettent d'explorer les artistes ;
l'API source ne fournit pas de morceaux audio.

## Lancer le projet

```powershell
go run .
```

Ouvrir ensuite <http://localhost:8080>.

## API configurable

L'API par défaut peut être remplacée par une instance compatible :

```powershell
$env:GROUPIE_TRACKER_API="https://votre-instance.example/api"
go run .
```

## Routes principales

- `/` : catalogue et filtres
- `/artist?id=<id>` : détail, membres, concerts et carte
- `/api/search?q=<texte>` : suggestions JSON
- `/api/filter?<paramètres>` : artistes filtrés en JSON
- `/api/geo?id=<id>` : géocodage des lieux en JSON
- `/health` : état du serveur

## Architecture

La structure du projet et le parcours des données sont décrits dans
[`docs/architecture.md`](docs/architecture.md).

## Validation

```powershell
go test ./...
go vet ./...
```