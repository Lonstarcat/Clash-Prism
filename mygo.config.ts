import { defineConfig } from "mygo-cli";

export default defineConfig({
  name: "Clash Prism",
  slug: "clash-prism",
  identifier: "dev.clashprism.app",
  version: "0.1.0",
  copyright: "Copyright © 2026 Clash Prism Contributors",
  publisher: "Clash Prism Contributors",
  license: "MIT",
  icon: "resources/icon.png",
  devUrl: "http://localhost:5173",
  devCommand: "bun run dev:web",
  buildCommand: "bun run build:web",
  frontendDist: "dist",
  bindings: "src/mygo.ts",
  out: "build",
  macos: {
    minimumSystemVersion: "13.0",
    dmgTitle: "Clash Prism",
  },
  windows: {
    displayName: "Clash Prism",
    installDirName: "Clash Prism",
  },
  updates: {
    publicKey: "fq895+d6/lMym+Icw7R7XKYHZiddRiTB/zB3mlSN1EM=",
    github: "Lonstarcat/Clash-Prism",
    changelog: "CHANGELOG.md",
    deltas: 3,
  },
});
