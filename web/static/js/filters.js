const cardsGrid = document.querySelector(".cards-grid");
const viewButtons = document.querySelectorAll(".toolbar-button[data-view]");
const sortButtons = document.querySelectorAll(".toolbar-button[data-sort]");

if (cardsGrid) {
    viewButtons.forEach((button) => {
        button.addEventListener("click", () => {
            const isListView = button.dataset.view === "list";

            cardsGrid.classList.toggle("view-list", isListView);
            cardsGrid.classList.toggle("view-blocks", !isListView);

            viewButtons.forEach((viewButton) => {
                viewButton.setAttribute("aria-pressed", String(viewButton === button));
            });
        });
    });

    sortButtons.forEach((button) => {
        button.addEventListener("click", () => {
            sortButtons.forEach((sortButton) => {
                sortButton.setAttribute("aria-pressed", String(sortButton === button));
            });

            document.dispatchEvent(new CustomEvent("artist-sort-change", {
                detail: button.dataset.sort,
            }));
        });
    });
}
