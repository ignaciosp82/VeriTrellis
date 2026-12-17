// Small enhancements for the landing page. Without JavaScript every
// walkthrough panel after the first stays hidden, so the first one still
// reads on its own, and the quick start can be copied by hand.
(function () {
  // Walkthrough tabs, following the WAI-ARIA tabs pattern.
  document.querySelectorAll("[data-tabs]").forEach((root) => {
    const tabs = Array.from(root.querySelectorAll('[role="tab"]'));
    const select = (tab) => {
      tabs.forEach((other) => {
        const selected = other === tab;
        other.setAttribute("aria-selected", String(selected));
        other.tabIndex = selected ? 0 : -1;
        document.getElementById(other.getAttribute("aria-controls")).hidden = !selected;
      });
      tab.focus();
    };
    tabs.forEach((tab, index) => {
      tab.addEventListener("click", () => select(tab));
      tab.addEventListener("keydown", (event) => {
        const step = { ArrowRight: 1, ArrowLeft: -1 }[event.key];
        if (step) select(tabs[(index + step + tabs.length) % tabs.length]);
        if (event.key === "Home") select(tabs[0]);
        if (event.key === "End") select(tabs[tabs.length - 1]);
      });
    });
  });

  // Copy buttons for command blocks.
  document.querySelectorAll("[data-copy]").forEach((button) => {
    const label = button.textContent;
    const done = document.documentElement.lang === "es" ? "Copiado" : "Copied";
    button.addEventListener("click", async () => {
      try {
        await navigator.clipboard.writeText(document.getElementById(button.dataset.copy).textContent);
        button.textContent = done;
        setTimeout(() => { button.textContent = label; }, 1500);
      } catch (error) {
        button.hidden = true;
      }
    });
  });
})();
