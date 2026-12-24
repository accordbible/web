<script setup lang="ts">
import { computed } from 'vue'

export interface AgentTreeNode {
  id: string
  label: string
  dir?: boolean
  children?: AgentTreeNode[]
}

const props = defineProps<{
  node: AgentTreeNode
  depth?: number
  expandedIds: Set<string>
  selectedId: string
  filterQuery?: string
  canManageFile: (id: string) => boolean
  t: (key: string) => string
}>()

const emit = defineEmits<{
  (e: 'toggle-dir', id: string): void
  (e: 'select-file', id: string): void
  (e: 'rename-file', id: string): void
  (e: 'delete-file', id: string): void
}>()

const currentDepth = computed(() => props.depth ?? 0)
const isExpanded = computed(() => {
  if (props.filterQuery && props.filterQuery.trim().length > 0) return true
  return props.expandedIds.has(props.node.id)
})
const isActive = computed(() => !props.node.dir && props.selectedId === props.node.id)

function nodeIcon(node: AgentTreeNode): string {
  if (node.dir) return isExpanded.value ? '📂' : '📁'
  const lower = (node.label || '').toLowerCase()
  if (lower.endsWith('.md') || lower.endsWith('.markdown')) return '📝'
  if (lower.endsWith('.docx')) return '📘'
  if (lower.endsWith('.json') || lower.endsWith('.yaml') || lower.endsWith('.yml')) return '⚙️'
  if (lower.endsWith('.csv') || lower.endsWith('.tsv')) return '📊'
  if (/\.(png|jpe?g|gif|webp|svg)$/.test(lower)) return '🖼️'
  if (lower.endsWith('.pdf')) return '📕'
  if (/\.(py|ts|js|go|rs|vue|html|css|sh)$/.test(lower)) return '💻'
  return '📄'
}

function onRowClick() {
  if (props.node.dir) {
    emit('toggle-dir', props.node.id)
  } else {
    emit('select-file', props.node.id)
  }
}
</script>

<template>
  <div class="bm-tree-item">
    <div
      class="bm-tree-row row items-center no-wrap"
      :class="{ 'bm-tree-row--active': isActive, 'bm-tree-row--dir': node.dir }"
      :style="{ paddingLeft: `${12 + currentDepth * 16}px` }"
      @click.stop="onRowClick"
    >
      <span class="bm-tree-caret">
        <template v-if="node.dir">{{ isExpanded ? '▾' : '▸' }}</template>
      </span>
      <span class="bm-tree-icon">{{ nodeIcon(node) }}</span>
      <span class="bm-tree-label ellipsis" :title="node.id">{{ node.label }}</span>

      <q-menu v-if="!node.dir && canManageFile(node.id)" context-menu auto-close>
        <q-list dense style="min-width: 190px">
          <q-item clickable @click="emit('rename-file', node.id)">
            <q-item-section avatar><q-icon name="drive_file_rename_outline" size="xs" /></q-item-section>
            <q-item-section>{{ t('Rename') }}</q-item-section>
          </q-item>
          <q-separator />
          <q-item clickable class="text-negative" @click="emit('delete-file', node.id)">
            <q-item-section avatar><q-icon name="delete" size="xs" /></q-item-section>
            <q-item-section>{{ t('Delete') }}</q-item-section>
          </q-item>
        </q-list>
      </q-menu>
    </div>

    <div v-if="node.dir && isExpanded && node.children?.length" class="bm-tree-children">
      <AgentFileTreeNode
        v-for="child in node.children"
        :key="child.id"
        :node="child"
        :depth="currentDepth + 1"
        :expanded-ids="expandedIds"
        :selected-id="selectedId"
        :filter-query="filterQuery"
        :can-manage-file="canManageFile"
        :t="t"
        @toggle-dir="emit('toggle-dir', $event)"
        @select-file="emit('select-file', $event)"
        @rename-file="emit('rename-file', $event)"
        @delete-file="emit('delete-file', $event)"
      />
    </div>
    <div
      v-else-if="node.dir && isExpanded && (!node.children || !node.children.length)"
      class="bm-tree-empty text-caption text-grey"
      :style="{ paddingLeft: `${36 + currentDepth * 16}px` }"
    >
      {{ t('No files yet') }}
    </div>
  </div>
</template>

<style scoped>
.bm-tree-row {
  min-height: 34px;
  padding: 4px 10px 4px 12px;
  border-radius: 6px;
  margin: 1px 4px;
  cursor: pointer;
  user-select: none;
  gap: 6px;
  font-size: 0.9rem;
  -webkit-tap-highlight-color: transparent;
}
.bm-tree-row:hover {
  background: rgba(128, 128, 128, 0.14);
}
.bm-tree-row:active {
  background: rgba(128, 128, 128, 0.22);
}
.bm-tree-row--active {
  background: rgba(128, 128, 128, 0.22);
  font-weight: 600;
}
.bm-tree-caret {
  width: 14px;
  flex-shrink: 0;
  text-align: center;
  font-size: 0.76rem;
  opacity: 0.72;
}
.bm-tree-icon {
  flex-shrink: 0;
  font-size: 0.92rem;
  line-height: 1;
}
.bm-tree-label {
  flex: 1;
  min-width: 0;
}
.bm-tree-empty {
  padding-top: 2px;
  padding-bottom: 4px;
  font-size: 0.78rem;
  opacity: 0.7;
}
</style>
