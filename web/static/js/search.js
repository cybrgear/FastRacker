const searchCardsGrid = document.querySelector(".cards-grid");
const searchInput = document.querySelector(".artist-search input");

if (searchCardsGrid) {
    const artistCards = Array.from(searchCardsGrid.querySelectorAll(".card"));
    const searchEmptyMessage = document.querySelector(".search-empty");
    let activeSort = "";

    const normalizeText = (text) => text
        .normalize("NFD")
        .replace(/[\u0300-\u036f]/g, "")
        .toLocaleLowerCase("fr")
        .replace(/[^a-z0-9]/g, "");

    const containsLettersInOrder = (name, query) => {
        let queryIndex = 0;

        for (const letter of name) {
            if (letter === query[queryIndex]) {
                queryIndex += 1;
            }
            if (queryIndex === query.length) {
                return true;
            }
        }

        return false;
    };

    const compareByLatestConcert = (leftCard, rightCard) => {
        const leftDate = Date.parse(leftCard.dataset.latestConcert);
        const rightDate = Date.parse(rightCard.dataset.latestConcert);
        const leftHasDate = Number.isFinite(leftDate);
        const rightHasDate = Number.isFinite(rightDate);

        if (!leftHasDate && !rightHasDate) {
            return 0;
        }
        if (!leftHasDate) {
            return 1;
        }
        if (!rightHasDate) {
            return -1;
        }

        return rightDate - leftDate;
    };

    const updateArtistResults = () => {
        const query = normalizeText(searchInput ? searchInput.value.trim() : "");
        const matches = artistCards
            .map((card, index) => ({
                card,
                index,
                name: normalizeText(card.dataset.name || ""),
            }))
            .filter(({ name }) => (
                !query || name.startsWith(query) || containsLettersInOrder(name, query)
            ));

        matches.sort((left, right) => {
            if (query) {
                const leftStartsWithQuery = left.name.startsWith(query);
                const rightStartsWithQuery = right.name.startsWith(query);
                if (leftStartsWithQuery !== rightStartsWithQuery) {
                    return leftStartsWithQuery ? -1 : 1;
                }
            }

            if (activeSort === "name") {
                return left.name.localeCompare(right.name, "fr") || left.index - right.index;
            }
            if (activeSort === "latest-concert") {
                return compareByLatestConcert(left.card, right.card) || left.index - right.index;
            }

            return left.index - right.index;
        });

        const matchingCards = new Set(matches.map(({ card }) => card));
        artistCards.forEach((card) => {
            card.hidden = !matchingCards.has(card);
        });
        searchCardsGrid.replaceChildren(
            ...matches.map(({ card }) => card),
            ...artistCards.filter((card) => !matchingCards.has(card))
        );

        if (searchEmptyMessage) {
            searchEmptyMessage.hidden = matches.length > 0;
        }
    };

    document.addEventListener("artist-sort-change", (event) => {
        activeSort = event.detail;
        updateArtistResults();
    });

    if (searchInput) {
        searchInput.addEventListener("input", updateArtistResults);
    }
}