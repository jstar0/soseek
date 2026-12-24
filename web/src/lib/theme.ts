import { useState } from "react";

export function useTheme() {
  const [dark, set] = useState(() => document.documentElement.classList.contains("dark"));
  return {
    dark,
    toggle: () => {
      const next = !dark;
      document.documentElement.classList.toggle("dark", next);
      try {
        localStorage.setItem("soseek.theme", next ? "dark" : "light");
      } catch {}
      set(next);
    },
  };
}
