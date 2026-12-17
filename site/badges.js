// Fills the live status cards from the Shields endpoint JSON that CI
// publishes next to this page (badges/<name>.json). If a file is missing,
// for example when the page is opened locally, the card shows "unavailable".
(function () {
  const palette = {
    "2E8540": "ok",
    "C53030": "bad",
    "1769AA": "info",
    "64748B": "muted",
  };

  document.querySelectorAll("[data-badge]").forEach(async (card) => {
    const value = card.querySelector(".stat-value");
    try {
      const response = await fetch(`badges/${card.dataset.badge}.json`, { cache: "no-cache" });
      if (!response.ok) throw new Error(response.status);
      const badge = await response.json();
      value.textContent = badge.message;
      card.querySelector(".stat-label").textContent = badge.label;
      card.classList.add(palette[String(badge.color).toUpperCase()] || "muted");
    } catch (error) {
      value.textContent = "unavailable";
      card.classList.add("muted");
    }
  });
})();
