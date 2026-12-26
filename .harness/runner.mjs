#!/usr/bin/env node
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { runTargetChecks } from "./upstream/scripts/target-runner.mjs";

const __dirname = dirname(fileURLToPath(import.meta.url));
const rootDir = resolve(__dirname, "..");

const res = await runTargetChecks({
  rootDir,
  objective: "Run Go vet, tests, and build verification for terminal-roguelike-elements",
  workMode: "delivery",
  serviceName: "terminal-roguelike-elements",
  otlpEndpoint: null,
  toolVersionProbes: [{ id: "go", cmd: "go", args: ["version"] }],
  checks: [
    { id: "go-vet", cmd: "go", args: ["vet", "./..."] },
    { id: "go-test", cmd: "go", args: ["test", "-v", "./..."] },
    { id: "go-build", cmd: "go", args: ["build", "./..."] },
  ],
});

console.log(JSON.stringify({ runId: res.runId, status: res.status, checks: res.checks }, null, 2));
process.exit(res.status === "completed" ? 0 : 1);
