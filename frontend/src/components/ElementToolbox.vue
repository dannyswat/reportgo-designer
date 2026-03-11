<script setup lang="ts">
import type { ElementType } from '../types'

defineProps<{
  elementTypes: ElementType[]
}>()

const emit = defineEmits<{
  'add-element': [type: string]
}>()

const handleDragStart = (event: DragEvent, type: string) => {
  event.dataTransfer?.setData('elementType', type)
}

const handleClick = (type: string) => {
  emit('add-element', type)
}

const getIcon = (icon: string): string => {
  const icons: Record<string, string> = {
    'text': '📝',
    'image': '🖼️',
    'table': '📊',
    'list': '📋',
    'list-check': '✅',
    'square': '⬜',
    'minus': '➖',
    'columns': '☰',
    'grid': '⊞',
    'arrow-down-up': '↕️',
    'scissors': '✂️'
  }
  return icons[icon] || '📦'
}
</script>

<template>
  <div class="toolbox">
    <h3>Elements</h3>
    <div class="element-list">
      <div
        v-for="elem in elementTypes"
        :key="elem.type"
        class="element-item"
        draggable="true"
        @dragstart="handleDragStart($event, elem.type)"
        @click="handleClick(elem.type)"
      >
        <span class="element-icon">{{ getIcon(elem.icon) }}</span>
        <span class="element-label">{{ elem.label }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.toolbox {
  background: #fff;
  padding: 12px;
  overflow-y: auto;
}

h3 {
  font-size: 12px;
  text-transform: uppercase;
  color: #666;
  margin-bottom: 12px;
  letter-spacing: 0.5px;
}

.element-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.element-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 12px;
  background: #f8f8f8;
  border: 1px solid #eee;
  border-radius: 6px;
  cursor: grab;
  transition: all 0.15s ease;
}

.element-item:hover {
  background: #e8f4ff;
  border-color: #b8d4f0;
}

.element-item:active {
  cursor: grabbing;
}

.element-icon {
  font-size: 18px;
}

.element-label {
  font-size: 13px;
  color: #333;
}
</style>
