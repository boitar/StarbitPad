import { defineConfig } from "mygo-cli";

export default defineConfig({
  name: "StarbitPad",
  identifier: "com.boitar.starbitpad",
  version: "2.0.0",
  icon: "assets/icons/starbitpad-256.png",
  // `mygo dev` runs devCommand and loads devUrl; `mygo build` runs
  // buildCommand and embeds frontendDist into the app.
  devUrl: "http://localhost:5173",
  devCommand: "bun run dev:web",
  buildCommand: "bun run build:web",
  frontendDist: "dist",
  bindings: "src/mygo.ts",
  out: "build",
  windows: { displayName: "StarbitPad" },
});
