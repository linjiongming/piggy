import { mkdirSync, mkdtempSync, realpathSync, rmSync, writeFileSync } from "node:fs"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { afterEach, describe, expect, it } from "vitest"

import { findMissingExports } from "../src/system/pi-loader.js"
import {
  compareSemver,
  locateLocalPi,
  OPTIONAL_PI_CODING_AGENT_EXPORTS,
  REQUIRED_PI_CODING_AGENT_EXPORTS,
  resolvePiCliPath,
} from "../src/system/pi-locator.js"

const tempDirs: string[] = []

function makeTempDir(): string {
  const dir = realpathSync(mkdtempSync(join(tmpdir(), "piggy-pi-locator-")))
  tempDirs.push(dir)
  return dir
}

function writeFakePi(nodeModulesDir: string, version: string, bin: unknown = "dist/bundle/cli.js") {
  const pkgDir = join(nodeModulesDir, "@earendil-works", "pi-coding-agent")
  mkdirSync(join(pkgDir, "dist", "bundle"), { recursive: true })
  writeFileSync(
    join(pkgDir, "package.json"),
    JSON.stringify({ name: "@earendil-works/pi-coding-agent", version, bin }),
    "utf8",
  )
  writeFileSync(join(pkgDir, "dist", "bundle", "cli.js"), "", "utf8")
  return pkgDir
}

afterEach(() => {
  for (const dir of tempDirs.splice(0)) rmSync(dir, { recursive: true, force: true })
})

describe("compareSemver", () => {
  it("compares node semver strings against minimum version", () => {
    expect(compareSemver("v24.22.1", [22, 22, 2])).toBe(true)
    expect(compareSemver("v22.22.2", [22, 22, 2])).toBe(true)
    expect(compareSemver("v22.22.1", [22, 22, 2])).toBe(false)
    expect(compareSemver("v20.19.0", [22, 22, 2])).toBe(false)
    expect(compareSemver("invalid", [22, 22, 2])).toBe(false)
  })
})

describe("REQUIRED_PI_CODING_AGENT_EXPORTS", () => {
  it("SHELL_COMMAND_ENV_VAR 只在 Pi 1.7.0 之后导出，缺了不算兼容性问题", () => {
    expect(REQUIRED_PI_CODING_AGENT_EXPORTS).not.toContain("SHELL_COMMAND_ENV_VAR")
    expect(OPTIONAL_PI_CODING_AGENT_EXPORTS).toContain("SHELL_COMMAND_ENV_VAR")
  })

  it("缺少必需导出时报出缺失项，缺少可选导出时不报", () => {
    const pi170 = Object.fromEntries(REQUIRED_PI_CODING_AGENT_EXPORTS.map((name) => [name, true]))

    expect(
      findMissingExports(pi170, REQUIRED_PI_CODING_AGENT_EXPORTS, OPTIONAL_PI_CODING_AGENT_EXPORTS),
    ).toEqual([])
    expect(findMissingExports({}, REQUIRED_PI_CODING_AGENT_EXPORTS)).toContain("createAgentSession")
  })
})

describe("locateLocalPi", () => {
  it("discovers managed pi install from current-version file", () => {
    const home = makeTempDir()
    const installRoot = join(home, ".pi", "agent", "install")
    const releaseNm = join(installRoot, "releases", "1.8.0", "node_modules")
    const pkgDir = writeFakePi(releaseNm, "1.8.0")
    mkdirSync(installRoot, { recursive: true })
    writeFileSync(join(installRoot, "current-version"), "1.8.0\n", "utf8")

    const found = locateLocalPi({ env: {}, homeDir: home, platform: "win32" })
    expect(found?.source).toBe("managed")
    expect(found?.version).toBe("1.8.0")
    expect(found?.packageDir).toBe(pkgDir)
    expect(found?.nodeModulesDir).toBe(releaseNm)
  })

  it("prefers explicit PIGGY_PI_NODE_MODULES over managed install", () => {
    const home = makeTempDir()
    const overrideNm = join(makeTempDir(), "node_modules")
    const pkgDir = writeFakePi(overrideNm, "1.9.0")

    const found = locateLocalPi({
      env: { PIGGY_PI_NODE_MODULES: overrideNm },
      homeDir: home,
      platform: "win32",
    })
    expect(found?.source).toBe("env")
    expect(found?.version).toBe("1.9.0")
    expect(found?.packageDir).toBe(pkgDir)
  })

  it("resolves cli path from package bin field", () => {
    const nm = join(makeTempDir(), "node_modules")
    const pkgDir = writeFakePi(nm, "1.8.0", { pi: "dist/bundle/cli.js" })
    expect(resolvePiCliPath(pkgDir)).toBe(join(pkgDir, "dist", "bundle", "cli.js"))
  })
})
