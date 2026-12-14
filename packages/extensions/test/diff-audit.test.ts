import { execFileSync } from "node:child_process"
import { mkdtempSync, rmSync, writeFileSync } from "node:fs"
import { tmpdir } from "node:os"
import { join } from "node:path"
import type { ExtensionAPI, ExtensionCommandContext } from "@earendil-works/pi-coding-agent"
import type { PiggyUiCard } from "@piggy/protocol"
import { afterEach, describe, expect, it } from "vitest"

import { createDiffAuditExtension, parseNumstat } from "../src/diff-audit/index.js"

const tempDirs: string[] = []

function makeTempDir(prefix: string): string {
  const dir = mkdtempSync(join(tmpdir(), prefix))
  tempDirs.push(dir)
  return dir
}

function git(cwd: string, ...args: string[]) {
  execFileSync("git", args, { cwd, stdio: "pipe", windowsHide: true })
}

function setupHarness(cwd: string) {
  let commandHandler: ((args: string, ctx: ExtensionCommandContext) => Promise<void>) | undefined
  const sent: Array<{ content: string; details?: { piggyUi?: PiggyUiCard } }> = []
  const workingMessages: Array<string | undefined> = []

  const api = {
    registerCommand(
      name: string,
      def: { handler: (args: string, ctx: ExtensionCommandContext) => Promise<void> },
    ) {
      if (name === "diff-audit") commandHandler = def.handler
    },
    sendMessage(msg: { content: string; details?: { piggyUi?: PiggyUiCard } }) {
      sent.push(msg)
    },
  } as unknown as ExtensionAPI

  createDiffAuditExtension()(api)

  const ctx = {
    cwd,
    ui: {
      setWorkingMessage(msg?: string) {
        workingMessages.push(msg)
      },
    },
  } as unknown as ExtensionCommandContext

  return {
    async run(args = "") {
      expect(commandHandler).toBeDefined()
      await commandHandler!(args, ctx)
    },
    sent,
    workingMessages,
  }
}

afterEach(() => {
  for (const dir of tempDirs.splice(0)) {
    rmSync(dir, { recursive: true, force: true, maxRetries: 5, retryDelay: 50 })
  }
})

describe("diff-audit 扩展", () => {
  it("解析 git diff --numstat 并合并重复路径", () => {
    const files = parseNumstat("10\t2\tsrc/a.ts\n-\t-\tassets/logo.png\n3\t1\tsrc/a.ts\n")
    expect(files).toEqual([
      { path: "src/a.ts", add: 13, del: 3 },
      { path: "assets/logo.png", add: 0, del: 0 },
    ])
  })

  it("非 Git 目录输出 warning notice_card 并清理 workingMessage", async () => {
    const dir = makeTempDir("piggy-diff-nongit-")
    const h = setupHarness(dir)

    await h.run()
    expect(h.workingMessages).toEqual(["正在分析 Git 变更…", undefined])
    expect(h.sent).toHaveLength(1)
    expect(h.sent[0]!.details?.piggyUi).toMatchObject({
      version: 1,
      kind: "notice_card",
      tone: "warning",
    })
  })

  it("干净仓库、工作区变更、未跟踪文件与 --staged 输出对应受控卡片", async () => {
    const dir = makeTempDir("piggy-diff-repo-")
    git(dir, "init")
    git(dir, "config", "user.email", "test@example.com")
    git(dir, "config", "user.name", "Test")
    git(dir, "config", "commit.gpgsign", "false")
    writeFileSync(join(dir, "a.ts"), "one\ntwo\n", "utf8")
    git(dir, "add", "a.ts")
    git(dir, "commit", "-m", "init")

    const h = setupHarness(dir)
    await h.run()
    expect(h.sent[0]!.details?.piggyUi).toMatchObject({
      version: 1,
      kind: "notice_card",
      tone: "info",
      title: "工作区干净",
    })

    writeFileSync(join(dir, "a.ts"), "one\nchanged\nthree\n", "utf8")
    git(dir, "add", "a.ts")
    writeFileSync(join(dir, "b.ts"), "x\ny\nz\n", "utf8")

    await h.run()
    const allCard = h.sent[1]!.details?.piggyUi
    expect(allCard?.kind).toBe("diff_summary")
    if (allCard?.kind === "diff_summary") {
      expect(allCard.files).toEqual([
        { path: "a.ts", add: 2, del: 1 },
        { path: "b.ts", add: 3, del: 0 },
      ])
      expect(allCard.detail).toContain("1 个未跟踪文件")
    }

    await h.run("--staged")
    const stagedCard = h.sent[2]!.details?.piggyUi
    expect(stagedCard?.kind).toBe("diff_summary")
    if (stagedCard?.kind === "diff_summary") {
      expect(stagedCard.files).toEqual([{ path: "a.ts", add: 2, del: 1 }])
    }
  }, 15_000)
})
