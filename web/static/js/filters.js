(() => {
  const form = document.querySelector("#filter-form");
  const grid = document.querySelector("#cards-grid");
  const count = document.querySelector("#result-count");
  if (!form || !grid) return;

  async function applyFilters(event) {
    if (event) event.preventDefault();
    const params = new URLSearchParams(new FormData(form));
    try {
      const response = await fetch("/api/filter?" + params.toString());
      if (!response.ok) throw new Error("Filtrage indisponible");
      const artists = await response.json();
      grid.innerHTML = "";
      count.textContent = artists.length;
      if (!artists.length) {
        grid.innerHTML = '<div class="empty-state"><h2>Aucun artiste trouvé</h2><p>Modifiez vos filtres pour élargir la sélection.</p></div>';
        return;
      }
      artists.forEach((artist) => {
        const article = document.createElement("article");
        article.className = "card";
        article.innerHTML =
          '<a href="/artist?id=' + artist.id + '">' +
          '<div class="card-image"><img src="' + escapeHTML(artist.image) + '" alt="' + escapeHTML(artist.name) + '" loading="lazy"></div>' +
          '<div class="card-body"><p class="card-kicker">' + artist.creationDate + " · " + artist.members.length + " membre" + (artist.members.length === 1 ? "" : "s") + '</p>' +
          "<h3>" + escapeHTML(artist.name) + '</h3><span class="card-link">Découvrir <b>→</b></span></div></a>';
        grid.appendChild(article);
      });
      window.history.replaceState({}, "", "/?" + params.toString());
    } catch (error) {
      grid.insertAdjacentHTML("beforeend", '<div class="empty-state"><h2>Erreur de filtrage</h2><p>Veuillez réessayer.</p></div>');
    }
  }

  function escapeHTML(value) {
    const element = document.createElement("span");
    element.textContent = value || "";
    return element.innerHTML;
  }

  form.addEventListener("submit", applyFilters);
  document.querySelector("#reset-filters")?.addEventListener("click", () => {
    form.reset();
    window.history.replaceState({}, "", "/");
    applyFilters();
  });
})();