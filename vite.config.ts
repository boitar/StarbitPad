import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { defineConfig, normalizePath } from "vite";

const prototypePath = fileURLToPath(new URL("./design-ref/index.html", import.meta.url));
const prototypeModule = `${normalizePath(prototypePath)}?raw`;

export default defineConfig({
  build: { assetsInlineLimit: 65536 },
  plugins: [{
    name: "v3-prototype-markup",
    enforce: "pre",
    load(id) {
      if (normalizePath(id) !== prototypeModule) return;
      this.addWatchFile(prototypePath);
      const html = readFileSync(prototypePath, "utf8");
      const markup = html.replace(/<script\b[^>]*>[\s\S]*?<\/script>/gi, "");
      return `export default ${JSON.stringify(markup)};`;
    },
  }],
  server: {
    port: 5173,
    strictPort: true,
    watch: { ignored: ["**/.mygo/**", "**/build/**", "**/release/**"] },
  },
});
