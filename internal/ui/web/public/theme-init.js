try {
  var pref = localStorage.getItem("t12-theme")
  if (pref === "light" || (pref === "system" && !matchMedia("(prefers-color-scheme: dark)").matches)) {
    document.documentElement.classList.remove("dark")
    document.querySelector('meta[name="color-scheme"]').content = "light"
  }
} catch (e) {}
