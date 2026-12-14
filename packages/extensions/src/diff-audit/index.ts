import { execFile } from "node:child_process"
import { readFile, stat } from "node:fs/promises"
import { join } from "node:path"
import { promisify } from "node:util"
import type { ExtensionAPI } from "@earendil-works/pi-coding-agent"
import type { PiggyUiCard, PiggyUiDiffFile } from "@piggy/protocol"

const execFileAsync = promisify(execFile)
const MAX_BUFFER = 4 * 1024 * 1024
const MAX_UNTRACKED_BYTES = 512 * 1024
const CARD_FILE_LIMIT = 30
const DIFF_AUDIT_TYPE = "diff-audit"

interface GitRunResult {
  ok: boolean
  stdout: string
  stderr: string
}

async function runGit(cwd: string, args: string[]): Promise<GitRunResult> {
  try {
    const { stdout, stderr } = await execFileAsync("git", args, {
      cwd,
      maxBuffer: MAX_BUFFER,
      windowsHide: true,
    })
    return { ok: true, stdout, stderr }
  } catch (error) {
    const err = error as { stdout?: string; stderr?: string; message?: string }
    return {
      ok: false,
      stdout: err.stdout ?? "",
      stderr: (err.stderr ?? err.message ?? String(error)).trim(),
    }
  }
}

export function parseNumstat(raw: string): PiggyUiDiffFile[] {
  const map = new Map<string, PiggyUiDiffFile>()

  for (const line of raw.split(/\r?\n/)) {
    if (!line) continue
    const [rawAdd, rawDel, ...rest] = line.split("\t")
    if (rawAdd === undefined || rawDel === undefined || rest.length === 0) continue
    const add = rawAdd === "-" ? 0 : Number.parseInt(rawAdd, 10)
    const del = rawDel === "-" ? 0 : Number.parseInt(rawDel, 10)
    const path = rest.join("\t").trim()
    if (!path || !Number.isFinite(add) || !Number.isFinite(del)) continue
    const prev = map.get(path)
    if (prev) {
      prev.add += Math.max(0, add)
      prev.del += Math.max(0, del)
    } else {
      map.set(path, { path, add: Math.max(0, add), del: Math.max(0, del) })
    }
  }

  return [...map.values()]
}

async function countUntrackedLines(cwd: string, relPath: string): Promise<number> {
  try {
    const full = join(cwd, relPath)
    const info = await stat(full)
    if (!info.isFile() || info.size === 0 || info.size > MAX_UNTRACKED_BYTES) return 0
    const buf = await readFile(full)
    if (buf.includes(0)) return 0
    const text = buf.toString("utf8")
    return text.endsWith("\n") ? text.split("\n").length - 1 : text.split("\n").length
  } catch {
    return 0
  }
}

async function collectDiff(
  cwd: string,
  rawArgs: string,
): Promise<{ card: PiggyUiCard; fallback: string }> {
  const top = await runGit(cwd, ["rev-parse", "--is-inside-work-tree"])
  if (!top.ok || top.stdout.trim() !== "true") {
    const body = "当前目录不是 Git 仓库，无法执行变更审计。"
    return {
      card: { version: 1, kind: "notice_card", title: "无法执行变更审计", body, tone: "warning" },
      fallback: body,
    }
  }

  const branchRes = await runGit(cwd, ["rev-parse", "--abbrev-ref", "HEAD"])
  const branch = branchRes.ok && branchRes.stdout.trim() ? branchRes.stdout.trim() : "HEAD"
  const arg = rawArgs.trim()
  const stagedOnly = arg === "--staged" || arg === "staged"
  const baseRef = !stagedOnly && arg ? arg : ""

  let files: PiggyUiDiffFile[] = []
  let untrackedCount = 0

  if (stagedOnly) {
    const res = await runGit(cwd, ["diff", "--cached", "--numstat"])
    if (!res.ok) {
      const body = res.stderr || "读取暂存区变更失败。"
      return {
        card: { version: 1, kind: "notice_card", title: "变更审计失败", body, tone: "danger" },
        fallback: body,
      }
    }
    files = parseNumstat(res.stdout)
  } else if (baseRef) {
    const res = await runGit(cwd, ["diff", "--numstat", baseRef])
    if (!res.ok) {
      const body = res.stderr || `无法对比基准 ${baseRef}。`
      return {
        card: { version: 1, kind: "notice_card", title: "变更审计失败", body, tone: "danger" },
        fallback: body,
      }
    }
    files = parseNumstat(res.stdout)
  } else {
    const headOk = (await runGit(cwd, ["rev-parse", "--verify", "HEAD"])).ok
    const diffRes = headOk
      ? await runGit(cwd, ["diff", "HEAD", "--numstat"])
      : await runGit(cwd, ["diff", "--cached", "--numstat"])
    if (!diffRes.ok) {
      const body = diffRes.stderr || "读取工作区变更失败。"
      return {
        card: { version: 1, kind: "notice_card", title: "变更审计失败", body, tone: "danger" },
        fallback: body,
      }
    }
    const merged = parseNumstat(diffRes.stdout)
    if (!headOk) {
      const unstaged = await runGit(cwd, ["diff", "--numstat"])
      if (unstaged.ok) {
        for (const f of parseNumstat(unstaged.stdout)) {
          const hit = merged.find((item) => item.path === f.path)
          if (hit) {
            hit.add += f.add
            hit.del += f.del
          } else {
            merged.push(f)
          }
        }
      }
    }
    const untrackedRes = await runGit(cwd, ["ls-files", "--others", "--exclude-standard"])
    if (untrackedRes.ok) {
      const untracked = untrackedRes.stdout
        .split(/\r?\n/)
        .map((line) => line.trim())
        .filter(Boolean)
      untrackedCount = untracked.length
      const existing = new Set(merged.map((item) => item.path))
      for (const rel of untracked) {
        if (existing.has(rel)) continue
        const add = await countUntrackedLines(cwd, rel)
        merged.push({ path: rel, add, del: 0 })
      }
    }
    files = merged
  }

  if (files.length === 0) {
    const scopeLabel = stagedOnly ? "暂存区" : baseRef ? `对比 ${baseRef}` : `分支 ${branch}`
    const body = `${scopeLabel}当前没有代码变更。`
    return {
      card: { version: 1, kind: "notice_card", title: "工作区干净", body, tone: "info" },
      fallback: body,
    }
  }

  files.sort((a, b) => b.add + b.del - (a.add + a.del) || a.path.localeCompare(b.path))
  const totalAdd = files.reduce((sum, f) => sum + f.add, 0)
  const totalDel = files.reduce((sum, f) => sum + f.del, 0)
  const prefix = stagedOnly
    ? "暂存区变更审计"
    : baseRef
      ? `变更审计（${baseRef}）`
      : `变更审计 · ${branch}`
  const title = `${prefix}（${files.length} 个文件，+${totalAdd} -${totalDel}）`
  const detailParts: string[] = []
  if (untrackedCount > 0) detailParts.push(`含 ${untrackedCount} 个未跟踪文件`)
  if (files.length > CARD_FILE_LIMIT) {
    detailParts.push(
      `卡片展示变更量前 ${CARD_FILE_LIMIT} 个，另有 ${files.length - CARD_FILE_LIMIT} 个文件`,
    )
  }
  const detail = detailParts.join(" · ")
  const shown = files.slice(0, CARD_FILE_LIMIT)
  const fallbackLines = [
    title,
    ...shown.map((f) => `  +${f.add} -${f.del}  ${f.path}`),
    ...(detail ? [detail] : []),
  ]

  return {
    card: {
      version: 1,
      kind: "diff_summary",
      title,
      files: shown,
      ...(detail ? { detail } : {}),
    },
    fallback: fallbackLines.join("\n"),
  }
}

export function createDiffAuditExtension() {
  return function diffAudit(pi: ExtensionAPI) {
    pi.registerCommand("diff-audit", {
      description: "审计当前工作区 Git 变更并输出变更卡片（支持 --staged 或基准分支）",
      handler: async (args, ctx) => {
        ctx.ui.setWorkingMessage("正在分析 Git 变更…")
        try {
          const { card, fallback } = await collectDiff(ctx.cwd, args)
          pi.sendMessage(
            {
              customType: DIFF_AUDIT_TYPE,
              content: fallback,
              display: true,
              details: { piggyUi: card },
            },
            { triggerTurn: false },
          )
        } finally {
          ctx.ui.setWorkingMessage()
        }
      },
    })
  }
}

export default createDiffAuditExtension()
