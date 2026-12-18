import type { Evidence, MindmapNode } from '../api/types'

export function mindmapMarkdown(root: MindmapNode): string {
  const lines = [`# ${root.text}`]
  const walk = (nodes: MindmapNode[] | undefined, depth: number) => {
    for (const node of nodes ?? []) {
      lines.push(`${'  '.repeat(depth)}- ${node.text}`)
      walk(node.children, depth + 1)
    }
  }
  walk(root.children, 0)
  return `${lines.join('\n')}\n`
}

export function earliestEvidenceMs(
  ids: string[] | undefined,
  evidence: Evidence[],
): number | undefined {
  let earliest: number | undefined
  for (const id of ids ?? []) {
    const item = evidence.find((candidate) => candidate.id === id)
    if (!item) continue
    const ms = item.timestamp_ms ?? item.start_ms
    if (ms === undefined || !Number.isFinite(ms) || ms < 0) continue
    if (earliest === undefined || ms < earliest) earliest = ms
  }
  return earliest
}

export function downloadMindmap(filename: string, root: MindmapNode) {
  const blob = new Blob([mindmapMarkdown(root)], { type: 'text/markdown;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.click()
  URL.revokeObjectURL(url)
}
