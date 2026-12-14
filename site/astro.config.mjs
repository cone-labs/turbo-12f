import { fileURLToPath } from "node:url"
import react from "@astrojs/react"
import tailwindcss from "@tailwindcss/vite"
import { defineConfig } from "astro/config"

export default defineConfig({
  site: "https://turbo-12f.ggff.net",
  output: "static",
  integrations: [react()],
  vite: {
    plugins: [tailwindcss()],
    resolve: {
      alias: {
        "@design": fileURLToPath(new URL("../design", import.meta.url)),
        "@geist": fileURLToPath(new URL("./node_modules/geist/dist/fonts", import.meta.url)),
      },
    },
  },
})
