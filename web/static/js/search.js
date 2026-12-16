(() => {
  const input = document.querySelector("#artist-search");
  const menu = document.querySelector("#search-suggestions");
  if (!input || !menu) return;

  document.addEventListener("keydown", (event) => {
    const active = document.activeElement;
    const isTyping = active instanceof HTMLElement &&
      (active.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(active.tagName));
    if (event.key === "/" && !isTyping && !event.metaKey && !event.ctrlKey && !event.altKey) {
      event.preventDefault();
      input.focus();
    } else if (event.key === "Escape") {
      menu.classList.remove("open");
    }
  });

  let timeout;
  input.addEventListener("input", () => {
    clearTimeout(timeout);
    const query = input.value.trim();
    if (query.length < 1) {
      menu.classList.remove("open");
      menu.innerHTML = "";
      return;
    }
    timeout = setTimeout(async () => {
      try {
        const response = await fetch("/api/search?q=" + encodeURIComponent(query));
        if (!response.ok) throw new Error("Recherche indisponible");
        const suggestions = await response.json();
        menu.innerHTML = "";
        suggestions.forEach((item) => {
          const button = document.createElement("button");
          button.type = "button";
          button.className = "suggestion";
          button.innerHTML = "<span></span><span></span>";
          button.children[0].textContent = item.label;
          button.children[1].textContent = item.type;
          button.addEventListener("click", () => {
            if (item.id) window.location.href = "/artist?id=" + item.id;
          });
          menu.appendChild(button);
        });
        menu.classList.toggle("open", suggestions.length > 0);
      } catch (error) {
        menu.classList.remove("open");
      }
    }, 180);
  });
  document.addEventListener("click", (event) => {
    if (!event.target.closest(".search-wrap")) menu.classList.remove("open");
  });
})();

