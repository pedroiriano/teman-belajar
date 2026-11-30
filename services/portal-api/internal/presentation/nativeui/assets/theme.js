(() => {
  const root = document.documentElement;
  const resolveMode = (mode) => {
    if (mode === "dark" || mode === "light") return mode;
    return window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
  };
  try {
    const values = JSON.parse(localStorage.getItem("tb-native-ui-appearance") || "{}");
    if (["system", "light", "dark"].includes(values.mode)) root.dataset.mode = values.mode;
    if (["pagi", "teduh", "senja"].includes(values.mood)) root.dataset.mood = values.mood;
    if (values.compact === true) root.dataset.compact = "true";
    if (localStorage.getItem("tb-admin-sidebar-collapsed") === "true") root.dataset.sidebar = "collapsed";
  } catch {
    // System color scheme remains available without browser storage.
  }
  root.dataset.resolvedMode = resolveMode(root.dataset.mode || "system");
  if (window.matchMedia) {
    window.matchMedia("(prefers-color-scheme: dark)").addEventListener("change", () => {
      root.dataset.resolvedMode = resolveMode(root.dataset.mode || "system");
    });
  }
})();
