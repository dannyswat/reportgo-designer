<script setup lang="ts">
import { SaveTemplate, ExportToXML } from '../../wailsjs/go/main/Designer'

defineProps<{
  template: any
}>()

const emit = defineEmits<{
  new: []
}>()

const handleNew = () => {
  emit('new')
}

const handleSave = async () => {
  // TODO: Implement file dialog
  console.log('Save clicked')
}

const handleExport = async () => {
  // TODO: Export to XML
  console.log('Export clicked')
}
</script>

<template>
  <div class="toolbar">
    <div class="toolbar-group">
      <button @click="handleNew" title="New Template">
        <span class="icon">📄</span>
        New
      </button>
      <button @click="handleSave" title="Save Template">
        <span class="icon">💾</span>
        Save
      </button>
      <button title="Open Template">
        <span class="icon">📂</span>
        Open
      </button>
    </div>
    <div class="toolbar-group">
      <button @click="handleExport" title="Export to XML">
        <span class="icon">📤</span>
        Export XML
      </button>
      <button title="Preview PDF">
        <span class="icon">👁️</span>
        Preview
      </button>
    </div>
    <div class="toolbar-title">
      {{ template?.name || 'ReportGo Designer' }}
    </div>
  </div>
</template>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 8px 16px;
  background: #333;
  color: white;
  border-bottom: 1px solid #222;
}

.toolbar-group {
  display: flex;
  gap: 4px;
}

.toolbar-group button {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 12px;
  border: none;
  background: #444;
  color: white;
  border-radius: 4px;
  cursor: pointer;
  font-size: 13px;
}

.toolbar-group button:hover {
  background: #555;
}

.icon {
  font-size: 16px;
}

.toolbar-title {
  margin-left: auto;
  font-weight: 500;
  color: #aaa;
}
</style>
