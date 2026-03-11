<script setup lang="ts">
import type { Section } from '../types'

defineProps<{
  sections: Section[]
  activeSectionIndex: number
}>()

const emit = defineEmits<{
  'update:activeSectionIndex': [index: number]
  'add-section': []
  'delete-section': [index: number]
  'edit-section': [index: number]
  'move-section': [fromIndex: number, direction: 'up' | 'down']
}>()

const handleDelete = (index: number, name: string) => {
  if (confirm(`Delete section "${name}"? This will remove all elements in it.`)) {
    emit('delete-section', index)
  }
}
</script>

<template>
  <div class="section-nav">
    <div class="nav-header">
      <span class="nav-title">Sections</span>
      <button @click="emit('add-section')" class="btn-add" title="Add section">+</button>
    </div>
    <div class="section-list">
      <div
        v-for="(section, index) in sections"
        :key="section.id"
        class="section-item"
        :class="{ active: index === activeSectionIndex }"
        @click="emit('update:activeSectionIndex', index)"
      >
        <div class="section-info">
          <span class="section-name">{{ section.name }}</span>
          <span class="section-badges">
            <span v-if="section.loop" class="badge badge-loop" title="Looped section">⟳</span>
            <span v-if="section.condition" class="badge badge-cond" title="Conditional section">?</span>
          </span>
        </div>
        <div class="section-actions" @click.stop>
          <button v-if="index > 0" @click="emit('move-section', index, 'up')" class="btn-sm" title="Move up">↑</button>
          <button v-if="index < sections.length - 1" @click="emit('move-section', index, 'down')" class="btn-sm" title="Move down">↓</button>
          <button @click="emit('edit-section', index)" class="btn-sm" title="Section settings">⚙</button>
          <button v-if="sections.length > 1" @click="handleDelete(index, section.name)" class="btn-sm btn-del" title="Delete section">✕</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.section-nav {
  border-bottom: 1px solid #ddd;
  background: #f9f9f9;
}
.nav-header {
  display: flex; justify-content: space-between; align-items: center;
  padding: 6px 10px; border-bottom: 1px solid #eee;
}
.nav-title { font-size: 11px; font-weight: 600; text-transform: uppercase; color: #888; }
.btn-add {
  width: 22px; height: 22px; border: none; background: #0066cc;
  color: white; border-radius: 4px; cursor: pointer; font-size: 14px;
  display: flex; align-items: center; justify-content: center;
}
.btn-add:hover { background: #0055aa; }
.section-list { max-height: 150px; overflow-y: auto; }
.section-item {
  display: flex; justify-content: space-between; align-items: center;
  padding: 6px 10px; cursor: pointer; border-bottom: 1px solid #eee;
}
.section-item:last-child { border-bottom: none; }
.section-item:hover { background: #eee; }
.section-item.active { background: #dde8f7; border-left: 3px solid #0066cc; }
.section-info { display: flex; align-items: center; gap: 6px; flex: 1; min-width: 0; }
.section-name { font-size: 13px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.section-badges { display: flex; gap: 2px; }
.badge {
  display: inline-flex; align-items: center; justify-content: center;
  width: 16px; height: 16px; border-radius: 3px; font-size: 10px; font-weight: 700;
}
.badge-loop { background: #e8f5e9; color: #2e7d32; }
.badge-cond { background: #fff3e0; color: #e65100; }
.section-actions { display: flex; gap: 2px; }
.btn-sm {
  width: 20px; height: 20px; border: none; background: transparent;
  cursor: pointer; font-size: 11px; border-radius: 3px; color: #666;
  display: flex; align-items: center; justify-content: center;
}
.btn-sm:hover { background: #ddd; }
.btn-del:hover { background: #fee; color: #c00; }
</style>
