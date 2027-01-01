// Runs before the first paint, so a kept choice never flashes: the theme, and
// whether the quick guide is open. Light and dark belong to assets/theme.js.
(() => {
  const root = document.documentElement;
  try {
    const look = localStorage.getItem("najm-online-look");
    if (/^(night|leaf|bloom|sprout|ocean)$/.test(look)) root.dataset.mjTheme = look;
    if (localStorage.getItem("najm-online-guide") === "open" && matchMedia("(min-width: 761px)").matches) root.classList.add("guide-on");
  } catch { /* storage is off: the page starts plain */ }
  if (!document.fullscreenEnabled) root.classList.add("no-full");
})();
