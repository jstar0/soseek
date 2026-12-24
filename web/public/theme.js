// Runs before the first paint, so a saved theme does not flash.
try {
  const saved = localStorage.getItem("soseek.theme");
  const dark = saved ? saved === "dark" : matchMedia("(prefers-color-scheme: dark)").matches;
  document.documentElement.classList.toggle("dark", dark);
} catch {}
