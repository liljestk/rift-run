import { execFileSync } from "node:child_process";
import { copyFileSync, existsSync, mkdirSync } from "node:fs";
import { join } from "node:path";

const outDir = join("web", "public");
mkdirSync(outDir, { recursive: true });

const env = { ...process.env, GOOS: "js", GOARCH: "wasm" };
execFileSync("go", ["build", "-o", join(outDir, "sim.wasm"), "."], {
  env,
  stdio: "inherit",
});

const goroot = execFileSync("go", ["env", "GOROOT"], {
  encoding: "utf8",
}).trim();
const candidates = [
  join(goroot, "lib", "wasm", "wasm_exec.js"),
  join(goroot, "misc", "wasm", "wasm_exec.js"),
];
const execSrc = candidates.find((p) => existsSync(p));
if (!execSrc) {
  throw Error("wasm_exec.js not found in GOROOT: " + goroot);
}
copyFileSync(execSrc, join(outDir, "wasm_exec.js"));
