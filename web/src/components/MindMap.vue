<script setup lang="ts">
import { computed } from 'vue'
import type { Evidence, MindmapNode } from '../api/types'
import { earliestEvidenceMs } from '../lib/mindmap'
import { timestamp } from '../lib/timeline'

const props = defineProps<{ mindmap: MindmapNode; evidence: Evidence[] }>()
const emit = defineEmits<{ seek: [ms: number] }>()
const rows = computed(() => {
  const out: { key: string; depth: number; node: MindmapNode; at?: number }[] = []
  const walk = (nodes: MindmapNode[] | undefined, depth: number, prefix: string) => {
    for (const [index, node] of (nodes ?? []).entries()) {
      const key = `${prefix}.${index}`
      out.push({
        key,
        depth,
        node,
        at: earliestEvidenceMs(node.evidence_ids, props.evidence),
      })
      walk(node.children, depth + 1, key)
    }
  }
  walk(props.mindmap.children, 0, 'n')
  return out
})
function select(at?: number) {
  if (at !== undefined) emit('seek', at)
}
</script>
<template>
  <section class="mindmap" aria-label="思维导图">
    <h4>思维导图</h4>
    <p class="mindmap-root"><span aria-hidden="true">◆</span>{{ mindmap.text }}</p>
    <ul>
      <li
        v-for="row in rows"
        :key="row.key"
        :class="{ branch: !row.node.evidence_ids?.length }"
        :style="{ marginLeft: `${row.depth * 18}px` }"
      >
        <button
          v-if="row.at !== undefined"
          class="mindmap-node"
          :title="`定位到 ${timestamp(row.at)}`"
          @click="select(row.at)"
        >
          <span class="mindmap-time">{{ timestamp(row.at) }}</span
          ><span>{{ row.node.text }}</span>
        </button>
        <span v-else class="mindmap-node static">
          <span>{{ row.node.text }}</span>
        </span>
      </li>
    </ul>
    <p v-if="!rows.length" class="muted">概要不含可展示的导图节点。</p>
  </section>
</template>
