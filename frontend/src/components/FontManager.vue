<script setup lang="ts">
import { ref } from 'vue'
import type { FontDefinition } from '../types'

const props = defineProps<{
  fonts: FontDefinition[]
}>()

const emit = defineEmits<{
  'update:fonts': [fonts: FontDefinition[]]
  close: []
}>()

const editingFont = ref<FontDefinition | null>(null)
const editingIndex = ref(-1)
const isCreating = ref(false)

const startCreate = () => {
  editingFont.value = { name: '', family: '', style: '', file: '' }
  editingIndex.value = -1
  isCreating.value = true
}

const startEdit = (font: FontDefinition, index: number) => {
  editingFont.value = { ...font }
  editingIndex.value = index
  isCreating.value = false
}

const cancelEdit = () => {
  editingFont.value = null
  editingIndex.value = -1
  isCreating.value = false
}

const saveFont = () => {
  if (!editingFont.value) return
  if (!editingFont.value.family || !editingFont.value.file) {
    alert('Family and file path are required')
    return
  }

  const newFonts = [...props.fonts]
  if (isCreating.value) {
    newFonts.push(editingFont.value)
  } else if (editingIndex.value >= 0) {
    newFonts[editingIndex.value] = editingFont.value
  }
  emit('update:fonts', newFonts)
  cancelEdit()
}

const deleteFont = (index: number) => {
  if (!confirm('Delete this font definition?')) return
  const newFonts = props.fonts.filter((_, i) => i !== index)
  emit('update:fonts', newFonts)
}

const fontStyleLabel = (style?: string) => {
  switch (style) {
    case 'B': return 'Bold'
    case 'I': return 'Italic'
    case 'BI': return 'Bold Italic'
    default: return 'Regular'
  }
}
</script>

<template>
  <div class="font-manager">
    <div class="header">
      <h2>Font Manager</h2>
      <button @click="emit('close')" class="close-btn">✕</button>
    </div>

    <div class="content">
      <div class="font-list">
        <div class="list-header">
          <h3>Custom Fonts</h3>
          <button @click="startCreate" class="btn-create">+ Add Font</button>
        </div>
        <div class="font-items">
          <div v-for="(font, index) in fonts" :key="index" class="font-item">
            <div class="font-info">
              <div class="font-name">{{ font.name || font.family }}</div>
              <div class="font-detail">{{ font.family }} · {{ fontStyleLabel(font.style) }}</div>
              <div class="font-file">{{ font.file }}</div>
            </div>
            <div class="font-actions">
              <button @click.stop="startEdit(font, index)" class="btn-edit">✏️</button>
              <button @click.stop="deleteFont(index)" class="btn-delete">🗑️</button>
            </div>
          </div>
          <div v-if="fonts.length === 0" class="empty-message">
            No custom fonts. Built-in PDF fonts (Arial, Helvetica, Times, Courier) are always available.
          </div>
        </div>
      </div>

      <div class="font-editor" v-if="editingFont">
        <h3>{{ isCreating ? 'Add Font' : 'Edit Font' }}</h3>
        <div class="form-group">
          <label>Name (identifier)</label>
          <input type="text" v-model="editingFont.name" placeholder="e.g. notosans" />
          <span class="hint">Optional internal name; used to reference this font definition</span>
        </div>
        <div class="form-group">
          <label>Family</label>
          <input type="text" v-model="editingFont.family" placeholder="e.g. Noto Sans" />
          <span class="hint">Font family name used in styles</span>
        </div>
        <div class="form-group">
          <label>Style</label>
          <select v-model="editingFont.style">
            <option value="">Regular</option>
            <option value="B">Bold</option>
            <option value="I">Italic</option>
            <option value="BI">Bold Italic</option>
          </select>
        </div>
        <div class="form-group">
          <label>File Path</label>
          <input type="text" v-model="editingFont.file" placeholder="fonts/Noto_Sans/static/NotoSans-Regular.ttf" />
          <span class="hint">Path to the .ttf file, relative to the reportgo working directory</span>
        </div>
        <div class="form-actions">
          <button @click="saveFont" class="btn-save">Save</button>
          <button @click="cancelEdit" class="btn-cancel">Cancel</button>
        </div>
      </div>

      <div class="empty-state" v-else>
        <p>Fonts declared here will be exported in the XML <code>&lt;fonts&gt;</code> block.</p>
        <p>Each entry maps a font family and style variant to a TTF file on disk.</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.font-manager {
  width: 750px;
  max-height: 80vh;
  background: white;
  border-radius: 8px;
  box-shadow: 0 4px 24px rgba(0, 0, 0, 0.3);
  display: flex;
  flex-direction: column;
}
.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  border-bottom: 1px solid #ddd;
}
.header h2 { font-size: 18px; margin: 0; }
.close-btn {
  background: none; border: none; font-size: 24px; cursor: pointer;
  color: #666; width: 32px; height: 32px; display: flex;
  align-items: center; justify-content: center; border-radius: 4px;
}
.close-btn:hover { background: #f0f0f0; }
.content {
  display: grid;
  grid-template-columns: 300px 1fr;
  flex: 1;
  overflow: hidden;
}
.font-list {
  border-right: 1px solid #ddd;
  display: flex;
  flex-direction: column;
}
.list-header {
  padding: 12px;
  border-bottom: 1px solid #eee;
}
.list-header h3 {
  font-size: 14px; margin: 0 0 8px; color: #666; text-transform: uppercase;
}
.btn-create {
  width: 100%; padding: 8px; background: #0066cc; color: white;
  border: none; border-radius: 4px; cursor: pointer; font-size: 13px;
}
.btn-create:hover { background: #0055aa; }
.font-items { overflow-y: auto; flex: 1; }
.font-item {
  display: flex; align-items: center; padding: 10px 12px;
  border-bottom: 1px solid #eee; gap: 8px;
}
.font-item:hover { background: #f8f8f8; }
.font-info { flex: 1; min-width: 0; }
.font-name { font-weight: 600; font-size: 13px; }
.font-detail { font-size: 12px; color: #666; }
.font-file { font-size: 11px; color: #999; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.font-actions { display: flex; gap: 4px; }
.font-actions button {
  background: none; border: none; cursor: pointer; font-size: 14px;
  padding: 4px; border-radius: 4px;
}
.font-actions button:hover { background: #eee; }
.font-editor, .empty-state { padding: 20px; }
.empty-state p { color: #666; font-size: 13px; margin-bottom: 8px; }
.empty-state code { background: #f0f0f0; padding: 1px 4px; border-radius: 3px; font-size: 12px; }
.form-group { margin-bottom: 12px; }
.form-group label {
  display: block; font-size: 12px; font-weight: 600;
  color: #555; margin-bottom: 4px;
}
.form-group input, .form-group select {
  width: 100%; padding: 8px; border: 1px solid #ccc;
  border-radius: 4px; font-size: 14px;
}
.hint { display: block; font-size: 11px; color: #999; margin-top: 2px; }
.form-actions { display: flex; gap: 8px; margin-top: 16px; }
.btn-save {
  padding: 8px 20px; background: #0066cc; color: white;
  border: none; border-radius: 4px; cursor: pointer;
}
.btn-save:hover { background: #0055aa; }
.btn-cancel {
  padding: 8px 20px; background: #eee; color: #333;
  border: none; border-radius: 4px; cursor: pointer;
}
.btn-cancel:hover { background: #ddd; }
.empty-message { padding: 20px 12px; color: #999; font-size: 13px; }
</style>
