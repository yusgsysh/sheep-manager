/* Applies the saved colour theme before first paint. CSP-safe external script. */
(function () {
  try {
    var stored = localStorage.getItem("sheep-manager.theme");
    var pref = stored === "light" || stored === "dark" || stored === "system" ? stored : "system";
    var dark = pref === "dark" || (pref === "system" && window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches);
    var root = document.documentElement;
    if (dark) root.classList.add("dark");
    root.style.colorScheme = dark ? "dark" : "light";
    var meta = document.querySelector('meta[name="theme-color"]');
    if (meta) meta.setAttribute("content", dark ? "#0f1511" : "#244436");
  } catch (error) {
    /* Storage can be unavailable; fall back to light. */
  }
})();
