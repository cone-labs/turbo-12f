#!/usr/bin/env node
// Rebuilds site templates from templates.json: for each entry, serve its Web Mirror Studio mirror, snapshot the page.
//
//   node build.mjs            every template
//   node build.mjs cloudflare vercel   only these ids
//
// WMS_DIR names the web-mirror-studio checkout (default ~/Projects/web-mirror-studio); its sites/<host> folders are the mirrors.
import { spawn, spawnSync } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import net from "node:net";
import path from "node:path";
import { fileURLToPath } from "node:url";

const here = path.dirname(fileURLToPath(import.meta.url));
const wms = process.env.WMS_DIR ?? path.join(process.env.HOME, "Projects/web-mirror-studio");
const out = path.join(here, "../../internal/ui/sitetemplates");
const entries = JSON.parse(readFileSync(path.join(here, "templates.json"), "utf8"));
// a flag written "@name" stands for the flags of presets.json[name]: pages of one site share their rules
const presets = existsSync(path.join(here, "presets.json")) ? JSON.parse(readFileSync(path.join(here, "presets.json"), "utf8")) : {};
const expand = (flags) => flags.flatMap((f) => (typeof f === "string" && f.startsWith("@") ? expand(presets[f.slice(1)] ?? []) : [f]));
const only = process.argv.slice(2);

const freePort = () =>
  new Promise((resolve) => {
    const s = net.createServer().listen(0, () => {
      const { port } = s.address();
      s.close(() => resolve(port));
    });
  });
const up = async (port) => {
  for (let i = 0; i < 50; i++) {
    try {
      if ((await fetch(`http://127.0.0.1:${port}/`)).status < 500) return true;
    } catch {
      /* not listening yet */
    }
    await new Promise((r) => setTimeout(r, 200));
  }
  return false;
};

let failed = 0;
for (const e of entries) {
  if (only.length && !only.includes(e.id)) continue;
  const port = await freePort();
  const server = spawn("node", ["src/cli.js", "serve", path.join(wms, "sites", e.site), "--port", String(port)], { cwd: wms, stdio: "ignore" });
  try {
    if (!(await up(port))) throw new Error(`the mirror of ${e.site} did not start`);
    const run = spawnSync("node", [path.join(here, "snapshot.mjs"), `http://127.0.0.1:${port}${e.path ?? "/"}`, out, "--name", e.id, "--source", `${e.site}${e.path ?? "/"}`, ...expand(e.flags ?? [])], { stdio: "inherit" });
    if (run.status !== 0) throw new Error(`snapshot of ${e.id} exited ${run.status}`);
  } catch (err) {
    failed++;
    console.error(`${e.id}: ${err.message}`);
  } finally {
    server.kill();
  }
}
process.exit(failed ? 1 : 0);
