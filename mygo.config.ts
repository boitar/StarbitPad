import { defineConfig } from "mygo-cli";

export default defineConfig({
  name: "PetitPlanetSuite",
  identifier: "com.example.petitplanetsuite",
  version: "2.0.0",
  // `mygo dev` runs devCommand and loads devUrl; `mygo build` runs
  // buildCommand and embeds frontendDist into the app.
  devUrl: "http://localhost:5173",
  devCommand: "bun run dev:web",
  buildCommand: "bun run build:web",
  frontendDist: "dist",
  bindings: "src/mygo.ts",
  out: "build",
  windows: { displayName: "星布谷地手柄助手" },
});
