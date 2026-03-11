<script setup lang="ts">
import { ref } from 'vue'
import type { TemplateData } from '../types'
import { fromBackendTemplate, toBackendTemplate } from '../templateAdapters'
import { 
  ExportFileDialog,
  ExportTemplateFile,
  SaveTemplate, 
  OpenFileDialog, 
  SaveFileDialog,
  OpenTemplate,
  GetCurrentFile
} from '../../wailsjs/go/main/Designer'

defineProps<{
  template: TemplateData | null
}>()

const emit = defineEmits<{
  new: []
  open: [template: TemplateData]
  updateFilename: [filename: string]
  openStyles: []
  openMetadata: []
  openPageSettings: []
  openFonts: []
  openHeader: []
  openFooter: []
}>()

const currentFilename = ref('')

const handleNew = () => {
  if (confirm('Are you sure? Any unsaved changes will be lost.')) {
    emit('new')
    currentFilename.value = ''
  }
}

const handleOpen = async () => {
  try {
    const filePath = await OpenFileDialog()
    if (!filePath) return // User cancelled
    
    const template = await OpenTemplate(filePath)
    emit('open', fromBackendTemplate(template))
    currentFilename.value = filePath
    emit('updateFilename', filePath)
  } catch (error) {
    console.error('Failed to open file:', error)
    alert('Failed to open file: ' + error)
  }
}

const handleSave = async (props: { template: TemplateData | null }) => {
  try {
    if (!props.template) return

    let filePath = await GetCurrentFile()
    
    if (!filePath) {
      // No current file, show Save As dialog
      const defaultName = props.template?.metadata?.name?.replace(/[^a-z0-9]/gi, '_') || 'template'
      filePath = await SaveFileDialog(defaultName + '.json')
      if (!filePath) return // User cancelled
    }
    
    await SaveTemplate(filePath, toBackendTemplate(props.template))
    currentFilename.value = filePath
    emit('updateFilename', filePath)
    console.log('Template saved successfully')
  } catch (error) {
    console.error('Failed to save file:', error)
    alert('Failed to save file: ' + error)
  }
}

const handleSaveAs = async (props: { template: TemplateData | null }) => {
  try {
    if (!props.template) return

    const defaultName = props.template?.metadata?.name?.replace(/[^a-z0-9]/gi, '_') || 'template'
    const filePath = await SaveFileDialog(defaultName + '.json')
    if (!filePath) return // User cancelled
    
    await SaveTemplate(filePath, toBackendTemplate(props.template))
    currentFilename.value = filePath
    emit('updateFilename', filePath)
    console.log('Template saved successfully')
  } catch (error) {
    console.error('Failed to save file:', error)
    alert('Failed to save file: ' + error)
  }
}

const handleExport = async (props: { template: TemplateData | null }) => {
  try {
    if (!props.template) return

    const defaultName = props.template.metadata?.name?.replace(/[^a-z0-9]/gi, '_') || 'template'
    const filePath = await ExportFileDialog(defaultName + '.xml')
    if (!filePath) return

    await ExportTemplateFile(filePath, toBackendTemplate(props.template))
    alert(`XML exported to ${filePath}`)
  } catch (error) {
    console.error('Failed to export:', error)
    alert('Failed to export: ' + error)
  }
}
</script>

<template>
  <div class="toolbar">
    <div class="toolbar-group">
      <button @click="handleNew" title="New Template">
        <span class="icon">📄</span>
        New
      </button>
      <button @click="handleOpen" title="Open Template">
        <span class="icon">📂</span>
        Open
      </button>
      <button @click="handleSave({ template })" title="Save Template">
        <span class="icon">💾</span>
        Save
      </button>
      <button @click="handleSaveAs({ template })" title="Save Template As...">
        <span class="icon">💾</span>
        Save As...
      </button>
    </div>
    <div class="toolbar-group">
      <button @click="emit('openStyles')" title="Manage Styles">
        <span class="icon">🎨</span>
        Styles
      </button>
      <button @click="emit('openFonts')" title="Manage Fonts">
        <span class="icon">🔤</span>
        Fonts
      </button>
    </div>
    <div class="toolbar-group">
      <button @click="emit('openMetadata')" title="Template Metadata">
        <span class="icon">📋</span>
        Metadata
      </button>
      <button @click="emit('openPageSettings')" title="Page Settings">
        <span class="icon">📐</span>
        Page
      </button>
      <button @click="emit('openHeader')" title="Edit Header">
        <span class="icon">⬆️</span>
        Header
      </button>
      <button @click="emit('openFooter')" title="Edit Footer">
        <span class="icon">⬇️</span>
        Footer
      </button>
    </div>
    <div class="toolbar-group">
      <button @click="handleExport({ template })" title="Export to XML">
        <span class="icon">📤</span>
        Export XML
      </button>
      <button title="Preview PDF">
        <span class="icon">👁️</span>
        Preview
      </button>
    </div>
    <div class="toolbar-title">
      {{ currentFilename || template?.metadata?.name || 'ReportGo Designer' }}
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
