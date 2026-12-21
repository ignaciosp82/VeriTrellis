// Fills the live status cards from the Shields endpoint JSON that CI
// publishes at the site root (badges/<name>.json). If a file is missing,
// for example when the page is opened locally, the card shows "unavailable".
// Card labels come from the page, so each language keeps its own wording.
(function () {
  const root = new URL(".", document.currentScript.src);
  const spanish = document.documentElement.lang === "es";
  const palette = {
    "2E8540": "ok",
    "C53030": "bad",
    "1769AA": "info",
    "64748B": "muted",
  };
  const words = {
    compliant: "cumple",
    incomplete: "incompleta",
    passing: "superada",
    failing: "fallida",
    unavailable: "no disponible",
    indeterminate: "indeterminada",
    passed: "aprobada",
    failed: "rechazada",
  };
  const say = (text) => {
    if (!spanish) return text;
    if (text === "1 violation") return "1 incumplimiento";
    return words[text] || text.replace(/^(\d+) violations$/, "$1 incumplimientos");
  };

  // Remember the language the visitor picked, so the root page does not
  // send them back to the other one.
  document.querySelectorAll("a[data-lang]").forEach((link) => {
    link.addEventListener("click", () => {
      try { localStorage.setItem("vt-lang", link.dataset.lang); } catch (error) {}
    });
  });

  document.querySelectorAll("[data-badge]").forEach(async (card) => {
    const value = card.querySelector(".stat-value");
    try {
      const response = await fetch(new URL(`badges/${card.dataset.badge}.json`, root), { cache: "no-cache" });
      if (!response.ok) throw new Error(response.status);
      const badge = await response.json();
      value.textContent = say(badge.message);
      card.classList.add(palette[String(badge.color).toUpperCase()] || "muted");
    } catch (error) {
      value.textContent = say("unavailable");
      card.classList.add("muted");
    }
  });
})();
