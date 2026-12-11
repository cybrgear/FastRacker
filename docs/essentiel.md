# Guide essentiel du projet

Ce document rassemble les notions utilisées dans FastRacker. Il sert de fiche de révision.

## 1. Architecture HTTP

Le navigateur envoie une requête au serveur Go avec `http.Request`. Le routeur choisit un
gestionnaire (`ServeMux`) puis celui-ci lit les données, prépare une réponse et utilise
`html/template` pour produire du HTML. Le client reçoit une réponse `http.ResponseWriter`.

Flux principal :

```text
Navigateur -> routeur Go -> store -> API JSON -> modèles Go -> template HTML
```

Un événement dynamique suit le même principe : JavaScript appelle `/api/search`,
`/api/filter` ou `/api/geo`, puis met à jour la page sans recharger le document.

## 2. JSON et modèles

Les modèles Go reproduisent la structure JSON. Les tags comme `json:"name"` assurent la
conversion automatique avec `encoding/json`.

- `Artist` contient les informations principales.
- `LocationIndex` contient les lieux, indexés par identifiant.
- `DateIndex` contient les dates, indexées par identifiant.
- `RelationIndex` relie chaque lieu à ses dates.
- `ArtistView` rassemble les données utiles à une page.

Une relation peut être réalisée dans un `Store` en utilisant l'ID commun aux quatre
ressources.

## 3. Récupération des données

`http.Client` effectue les requêtes externes avec un timeout. Il faut toujours :

1. vérifier que l'appel ne renvoie pas d'erreur réseau ;
2. vérifier le code HTTP ;
3. fermer le corps de la réponse ;
4. décoder le JSON ;
5. renvoyer une erreur métier compréhensible.

Le cache du projet évite de rappeler l'API à chaque requête HTTP.

## 4. Templates, HTML et CSS

`html/template` échappe automatiquement les données dangereuses. Les boucles `{{range}}`
parcourent les collections et `{{if}}` gère les alternatives.

Le CSS sépare la présentation du contenu. Les variables CSS servent à maintenir les couleurs
cohérentes. Les media queries adaptent les cartes aux écrans mobiles.

## 5. Recherche

La recherche normalise le texte en minuscules pour ignorer la casse. Elle parcourt les noms,
membres, lieux, premier album et année de création. Chaque suggestion indique son type.

JavaScript utilise `fetch`, `encodeURIComponent`, `setTimeout` et `Abort`/debounce conceptuel
pour éviter une requête à chaque frappe.

## 6. Filtres

Les filtres servent à transformer une collection complète en sous-ensemble :

- intervalle numérique : création et nombre de membres ;
- intervalle de date : premier album ;
- correspondance textuelle : lieux.

Chaque fonction vérifie les bornes puis ajoute l'artiste au résultat uniquement si toutes
les conditions sont vraies.

## 7. Géocodage et carte

Le géocodage transforme une adresse texte en latitude/longitude. FastRacker appelle
Nominatim côté Go, puis transmet les coordonnées au navigateur.

Leaflet affiche ensuite les marqueurs sur une carte OpenStreetMap. Le cache Go évite de
refaire les mêmes requêtes géographiques.

## 8. Gestion des erreurs

Les erreurs importantes doivent être visibles, mais les détails internes ne doivent pas être
exposés à l'utilisateur. Utilisez des statuts HTTP comme `400`, `404`, `405`, `500` et une
page dédiée. Le middleware `Recover` évite qu'une panique ne fasse tomber tout le serveur.

## 9. Concurrence

Un serveur HTTP traite plusieurs requêtes simultanément. Tout état partagé doit être
protégé. `sync.RWMutex` permet plusieurs lectures simultanées et protège les écritures du
cache. Les goroutines sont utiles pour paralléliser des traitements, mais ici elles ne sont
pas nécessaires pour un petit cache séquentiel.

## 10. Tests

Les tests unitaires Go vérifient des fonctions isolées avec `testing`. Les tests HTTP peuvent
simuler des réponses avec `httptest`. Les cas importants sont :

- filtre sans résultat ;
- recherche sans casse ;
- lieu contenant un autre lieu ;
- identifiant artiste invalide ;
- API externe indisponible ;
- réponse JSON invalide ;
- panique serveur protégée par le middleware.
