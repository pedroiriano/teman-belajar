(() => {
  try {
    const values = JSON.parse(localStorage.getItem("tb-native-ui-appearance") || "{}");
    const root = document.documentElement;
    if (["system", "light", "dark"].includes(values.mode)) root.dataset.mode = values.mode;
    if (["pagi", "teduh", "senja"].includes(values.mood)) root.dataset.mood = values.mood;
    if (values.compact === true) root.dataset.compact = "true";
    if (localStorage.getItem("tb-admin-sidebar-collapsed") === "true") root.dataset.sidebar = "collapsed";
  } catch {
    // System color scheme remains available without browser storage.
  }
})();
