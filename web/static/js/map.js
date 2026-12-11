(() => {
  const section = document.querySelector(".map-section");
  if (!section || typeof window.L === "undefined") return;
  const id = section.dataset.artistId;
  const status = document.querySelector("#map-status");

  fetch("/api/geo?id=" + encodeURIComponent(id))
    .then((response) => {
      if (!response.ok) throw new Error("Carte indisponible");
      return response.json();
    })
    .then((locations) => {
      const map = L.map("concert-map").setView([48.8566, 2.3522], 2);
      L.tileLayer("https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png", {
        attribution: "&copy; OpenStreetMap",
        maxZoom: 18
      }).addTo(map);
      if (!locations.length) {
        status.textContent = "Aucun lieu géolocalisé.";
        return;
      }
      const bounds = [];
      locations.forEach((item) => {
        L.marker([item.point.lat, item.point.lon])
          .addTo(map)
          .bindPopup(item.address);
        bounds.push([item.point.lat, item.point.lon]);
      });
      if (bounds.length === 1) map.setView(bounds[0], 8);
      else map.fitBounds(bounds, { padding: [30, 30] });
      status.textContent = locations.length + " lieu" + (locations.length > 1 ? "x" : "") + " trouvé" + (locations.length > 1 ? "s" : "");
    })
    .catch(() => {
      status.textContent = "Carte temporairement indisponible.";
    });
})();