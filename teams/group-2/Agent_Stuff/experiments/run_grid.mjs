import { existsSync } from "node:fs";
import { copyFile, mkdir, mkdtemp, readdir, readFile, rm, writeFile } from "node:fs/promises";
import { spawn } from "node:child_process";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const expDir = dirname(fileURLToPath(import.meta.url));
const repoRoot = resolve(expDir, "..", "..", "..", "..");
const teamsDir = join(repoRoot, "teams");
const resultsDir = join(expDir, "results");
const figuresDir = join(expDir, "figures");

function resolveGoBinary() {
  if (process.env.GO_BINARY && existsSync(process.env.GO_BINARY)) {
    return process.env.GO_BINARY;
  }
  const winDefault = "C:\\Program Files\\Go\\bin\\go.exe";
  if (process.platform === "win32" && existsSync(winDefault)) {
    return winDefault;
  }
  return "go";
}

function runProcess(cmd, args, cwd) {
  return new Promise((resolvePromise, reject) => {
    const child = spawn(cmd, args, { cwd, stdio: "inherit" });
    child.once("error", reject);
    child.once("exit", (code) => {
      if (code === 0) resolvePromise();
      else reject(new Error(`${cmd} ${args.join(" ")} exited with code ${code}`));
    });
  });
}

function shimSource(pkgName) {
  return `package ${pkgName}

import (
\t"math/rand"
\t"selforg-garden/pkg/society"
)

type View = society.Observation
type Action = society.Decision
type Rule = society.Rule
type Proposal = society.ProposalInput
type Order = society.Order
type Offer = society.Offer
type RecordQuery = society.RecordQuery
type VoteChoice = society.VoteChoice

func NewRandom(seed int64) *rand.Rand { return rand.New(rand.NewSource(seed)) }
`;
}

async function stageGroupPackage(groupNum, tmpRoot) {
  const pkgName = `g${groupNum}`;
  const srcDir = join(teamsDir, `group-${groupNum}`);
  const dstDir = join(tmpRoot, pkgName);
  await mkdir(dstDir, { recursive: true });

  const entries = await readdir(srcDir, { withFileTypes: true });
  const goFiles = entries
    .filter((e) => e.isFile() && e.name.endsWith(".go") && !e.name.endsWith("_test.go"))
    .map((e) => e.name)
    .sort();

  if (goFiles.length === 0) {
    throw new Error(`No .go files found in ${srcDir}`);
  }

  for (const filename of goFiles) {
    const raw = await readFile(join(srcDir, filename), "utf8");
    const rewritten = raw.replace(/^package\s+main\b/m, `package ${pkgName}`);
    await writeFile(join(dstDir, filename), rewritten, "utf8");
  }
  await writeFile(join(dstDir, "shim.go"), shimSource(pkgName), "utf8");
}

async function main() {
  const args = process.argv.slice(2);
  const smoke = args.includes("--smoke");
  const skipPlot = args.includes("--no-plot");
  const workersFlag = args.find((a) => a.startsWith("--workers="));

  await mkdir(resultsDir, { recursive: true });
  await mkdir(figuresDir, { recursive: true });

  const tmpRoot = await mkdtemp(join(tmpdir(), "somas-grid-"));
  try {
    for (let n = 1; n <= 6; n++) {
      await stageGroupPackage(n, tmpRoot);
    }

    const goMod = `module somasgrid

go 1.23

require selforg-garden v0.0.0

replace selforg-garden => ${repoRoot.replace(/\\/g, "/")}
`;
    await writeFile(join(tmpRoot, "go.mod"), goMod, "utf8");
    await copyFile(join(expDir, "bench_template.go"), join(tmpRoot, "main.go"));

    const targetResults = smoke ? join(tmpRoot, "smoke_results") : resultsDir;
    const targetFigures = smoke ? join(tmpRoot, "smoke_figures") : figuresDir;
    await mkdir(targetResults, { recursive: true });
    await mkdir(targetFigures, { recursive: true });

    const goBin = resolveGoBinary();
    const goArgs = ["run", "-tags", "agent", ".", "-out", targetResults];
    if (smoke) goArgs.push("-smoke");
    if (workersFlag) goArgs.push("-workers", workersFlag.split("=")[1]);

    await runProcess(goBin, goArgs, tmpRoot);

    if (!skipPlot) {
      await runProcess("python", [join(expDir, "plot_results.py"), targetResults, targetFigures], expDir);
    }
  } finally {
    await rm(tmpRoot, { recursive: true, force: true });
  }
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
