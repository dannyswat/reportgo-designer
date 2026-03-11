<script setup lang="ts">
import { ref, computed } from 'vue'
import type { Style } from '../types'

const props = defineProps<{
  styles: Style[]
  fontFamilies?: string[]
}>()

const availableFontFamilies = computed(() => {
  const builtIn = ['Arial', 'Helvetica', 'Times', 'Courier', 'Verdana', 'Georgia']
  const custom = (props.fontFamilies || []).filter(f => !builtIn.includes(f))
  return [...builtIn, ...custom]
})

const otherStyleNames = computed(() => {
  if (!editingStyle.value) return props.styles.map(s => s.name)
  return props.styles.filter(s => s.name !== editingStyle.value!.name).map(s => s.name)
})

const emit = defineEmits<{
  'update:styles': [styles: Style[]]
  'close': []
}>()

const selectedStyleName = ref<string | null>(null)
const editingStyle = ref<Style | null>(null)
const isCreating = ref(false)

const selectedStyle = computed(() => {
  if (!selectedStyleName.value) return null
  return props.styles.find(s => s.name === selectedStyleName.value) || null
})

const startCreate = () => {
  editingStyle.value = {
    name: 'new-style',
    extends: '',
    fontFamily: 'Arial',
    fontSize: 12,
    fontStyle: '',
    textColor: '#000000',
    fillColor: '#ffffff',
    align: 'L',
    lineHeight: 0
  }
  isCreating.value = true
  selectedStyleName.value = null
}

const startEdit = (style: Style) => {
  editingStyle.value = { ...style }
  isCreating.value = false
}

const cancelEdit = () => {
  editingStyle.value = null
  isCreating.value = false
}

const saveStyle = () => {
  if (!editingStyle.value) return
  
  const newStyles = [...props.styles]
  
  if (isCreating.value) {
    // Check for duplicate name
    if (newStyles.some(s => s.name === editingStyle.value!.name)) {
      alert('A style with this name already exists')
      return
    }
    newStyles.push(editingStyle.value)
  } else {
    // Update existing style
    const index = newStyles.findIndex(s => s.name === editingStyle.value!.name)
    if (index !== -1) {
      newStyles[index] = editingStyle.value
    }
  }
  
  emit('update:styles', newStyles)
  selectedStyleName.value = editingStyle.value.name
  editingStyle.value = null
  isCreating.value = false
}

const deleteStyle = (styleName: string) => {
  if (!confirm(`Delete style "${styleName}"?`)) return
  
  const newStyles = props.styles.filter(s => s.name !== styleName)
  emit('update:styles', newStyles)
  
  if (selectedStyleName.value === styleName) {
    selectedStyleName.value = null
  }
}

const getPreviewStyle = (style: Style) => {
  const align = style.align === 'C' ? 'center' : style.align === 'R' ? 'right' : 'left'
  return {
    fontFamily: style.fontFamily || 'Arial',
    fontSize: `${style.fontSize || 12}px`,
    fontWeight: style.fontStyle?.includes('B') ? 'bold' : 'normal',
    fontStyle: style.fontStyle?.includes('I') ? 'italic' : 'normal',
    color: style.textColor || '#000000',
    backgroundColor: style.fillColor || 'transparent',
    textAlign: align as 'left' | 'center' | 'right',
    padding: '4px 8px'
  }
}
</script>

<template>
  <div class="style-manager">
    <div class="header">
      <h2>Style Manager</h2>
      <button @click="emit('close')" class="close-btn">✕</button>
    </div>
    
    <div class="content">
      <div class="styles-list">
        <div class="list-header">
          <h3>Styles</h3>
          <button @click="startCreate" class="btn-create">+ New Style</button>
        </div>
        
        <div class="style-items">
          <div
            v-for="style in styles"
            :key="style.name"
            class="style-item"
            :class="{ selected: selectedStyleName === style.name }"
            @click="selectedStyleName = style.name"
          >
            <div class="style-name">{{ style.name }}</div>
            <div class="style-preview" :style="getPreviewStyle(style)">
              Sample Text
            </div>
            <div class="style-actions">
              <button @click.stop="startEdit(style)" class="btn-edit">✏️</button>
              <button @click.stop="deleteStyle(style.name)" class="btn-delete">🗑️</button>
            </div>
          </div>
          
          <div v-if="styles.length === 0" class="empty-message">
            No styles defined. Click "New Style" to create one.
          </div>
        </div>
      </div>
      
      <div class="style-editor" v-if="editingStyle">
        <h3>{{ isCreating ? 'Create Style' : 'Edit Style' }}</h3>
        
        <div class="form-group">
          <label>Style Name</label>
          <input 
            type="text" 
            v-model="editingStyle.name"
            :disabled="!isCreating"
            placeholder="my-style"
          >
        </div>
        
        <div class="form-group">
          <label>Extends</label>
          <select v-model="editingStyle.extends">
            <option value="">— None —</option>
            <option v-for="name in otherStyleNames" :key="name" :value="name">{{ name }}</option>
          </select>
          <span class="hint" v-if="editingStyle.extends">Inherits properties from "{{ editingStyle.extends }}"</span>
        </div>

        <div class="form-group">
          <label>Font Family</label>
          <select v-model="editingStyle.fontFamily">
            <option v-for="f in availableFontFamilies" :key="f" :value="f">{{ f }}</option>
          </select>
        </div>
        
        <div class="form-group">
          <label>Font Size</label>
          <input type="number" v-model.number="editingStyle.fontSize" min="6" max="72">
        </div>
        
        <div class="form-group">
          <label>Font Style</label>
          <select v-model="editingStyle.fontStyle">
            <option value="">Regular</option>
            <option value="B">Bold</option>
            <option value="I">Italic</option>
            <option value="BI">Bold Italic</option>
          </select>
        </div>
        
        <div class="form-group">
          <label>Text Color</label>
          <input type="color" v-model="editingStyle.textColor">
        </div>
        
        <div class="form-group">
          <label>Fill Color</label>
          <input type="color" v-model="editingStyle.fillColor">
        </div>
        
        <div class="form-group">
          <label>Text Align</label>
          <select v-model="editingStyle.align">
            <option value="L">Left</option>
            <option value="C">Center</option>
            <option value="R">Right</option>
          </select>
        </div>
        
        <div class="form-group">
          <label>Line Height</label>
          <input type="number" v-model.number="editingStyle.lineHeight" min="0" max="50" step="0.5">
        </div>
        
        <div class="form-group">
          <label>Preview</label>
          <div class="preview-box" :style="getPreviewStyle(editingStyle)">
            The quick brown fox jumps over the lazy dog
          </div>
        </div>
        
        <div class="form-actions">
          <button @click="saveStyle" class="btn-save">Save</button>
          <button @click="cancelEdit" class="btn-cancel">Cancel</button>
        </div>
      </div>
      
      <div class="style-detail" v-else-if="selectedStyle">
        <h3>{{ selectedStyle.name }}</h3>
        
        <div class="detail-row" v-if="selectedStyle.extends">
          <span class="label">Extends:</span>
          <span class="value">{{ selectedStyle.extends }}</span>
        </div>
        
        <div class="detail-row">
          <span class="label">Font:</span>
          <span class="value">{{ selectedStyle.fontFamily || 'Arial' }} {{ selectedStyle.fontSize || 12 }}pt</span>
        </div>
        
        <div class="detail-row">
          <span class="label">Style:</span>
          <span class="value">{{ selectedStyle.fontStyle || 'Regular' }}</span>
        </div>
        
        <div class="detail-row">
          <span class="label">Text Color:</span>
          <span class="value">
            <span class="color-swatch" :style="{ backgroundColor: selectedStyle.textColor }"></span>
            {{ selectedStyle.textColor || '#000000' }}
          </span>
        </div>
        
        <div class="detail-row" v-if="selectedStyle.fillColor">
          <span class="label">Fill Color:</span>
          <span class="value">
            <span class="color-swatch" :style="{ backgroundColor: selectedStyle.fillColor }"></span>
            {{ selectedStyle.fillColor }}
          </span>
        </div>
        
        <div class="detail-row">
          <span class="label">Alignment:</span>
          <span class="value">{{ selectedStyle.align === 'L' ? 'Left' : selectedStyle.align === 'C' ? 'Center' : 'Right' }}</span>
        </div>
        
        <div class="detail-row" v-if="selectedStyle.lineHeight">
          <span class="label">Line Height:</span>
          <span class="value">{{ selectedStyle.lineHeight }}mm</span>
        </div>
        
        <div class="preview-section">
          <h4>Preview</h4>
          <div class="preview-box" :style="getPreviewStyle(selectedStyle)">
            The quick brown fox jumps over the lazy dog<br>
            Lorem ipsum dolor sit amet, consectetur adipiscing elit.
          </div>
        </div>
        
        <button @click="startEdit(selectedStyle)" class="btn-edit-detail">Edit Style</button>
      </div>
      
      <div class="empty-state" v-else>
        <p>Select a style to view details or create a new style</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.style-manager {
  position: fixed;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  width: 800px;
  max-height: 80vh;
  background: white;
  border-radius: 8px;
  box-shadow: 0 4px 24px rgba(0, 0, 0, 0.3);
  display: flex;
  flex-direction: column;
  z-index: 1000;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  border-bottom: 1px solid #ddd;
}

.header h2 {
  font-size: 18px;
  margin: 0;
}

.close-btn {
  background: none;
  border: none;
  font-size: 24px;
  cursor: pointer;
  color: #666;
  padding: 0;
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 4px;
}

.close-btn:hover {
  background: #f0f0f0;
}

.content {
  display: grid;
  grid-template-columns: 250px 1fr;
  flex: 1;
  overflow: hidden;
}

.styles-list {
  border-right: 1px solid #ddd;
  display: flex;
  flex-direction: column;
}

.list-header {
  padding: 12px;
  border-bottom: 1px solid #eee;
}

.list-header h3 {
  font-size: 14px;
  margin: 0 0 8px 0;
  color: #666;
  text-transform: uppercase;
}

.btn-create {
  width: 100%;
  padding: 8px;
  background: #0066cc;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 13px;
}

.btn-create:hover {
  background: #0052a3;
}

.style-items {
  flex: 1;
  overflow-y: auto;
}

.style-item {
  padding: 12px;
  border-bottom: 1px solid #eee;
  cursor: pointer;
  transition: background 0.15s;
}

.style-item:hover {
  background: #f5f5f5;
}

.style-item.selected {
  background: #e8f4ff;
  border-left: 3px solid #0066cc;
}

.style-name {
  font-weight: 600;
  font-size: 13px;
  margin-bottom: 6px;
}

.style-preview {
  font-size: 11px;
  margin-bottom: 6px;
  border-radius: 3px;
}

.style-actions {
  display: flex;
  gap: 4px;
}

.btn-edit, .btn-delete {
  background: none;
  border: 1px solid #ddd;
  padding: 4px 8px;
  border-radius: 3px;
  cursor: pointer;
  font-size: 14px;
}

.btn-edit:hover {
  background: #f0f0f0;
}

.btn-delete:hover {
  background: #fee;
  border-color: #fcc;
}

.empty-message {
  padding: 20px;
  text-align: center;
  color: #999;
  font-size: 13px;
}

.style-editor, .style-detail, .empty-state {
  padding: 20px;
  overflow-y: auto;
}

.style-editor h3, .style-detail h3 {
  margin: 0 0 16px 0;
  font-size: 16px;
}

.form-group {
  margin-bottom: 16px;
}

.form-group label {
  display: block;
  font-size: 12px;
  font-weight: 600;
  margin-bottom: 4px;
  color: #555;
}

.form-group input, .form-group select {
  width: 100%;
  padding: 8px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 13px;
}

.form-group input:focus, .form-group select:focus {
  outline: none;
  border-color: #0066cc;
}

.form-group input[type="color"] {
  height: 40px;
  cursor: pointer;
}

.hint {
  display: block;
  font-size: 11px;
  color: #999;
  margin-top: 2px;
}

.preview-box {
  border: 1px solid #ddd;
  border-radius: 4px;
  padding: 12px;
  min-height: 60px;
}

.form-actions {
  display: flex;
  gap: 8px;
  margin-top: 20px;
}

.btn-save, .btn-cancel {
  flex: 1;
  padding: 10px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
}

.btn-save {
  background: #0066cc;
  color: white;
}

.btn-save:hover {
  background: #0052a3;
}

.btn-cancel {
  background: #f0f0f0;
  color: #333;
}

.btn-cancel:hover {
  background: #e0e0e0;
}

.detail-row {
  display: flex;
  justify-content: space-between;
  padding: 10px 0;
  border-bottom: 1px solid #eee;
  font-size: 13px;
}

.detail-row .label {
  font-weight: 600;
  color: #666;
}

.detail-row .value {
  color: #333;
  display: flex;
  align-items: center;
  gap: 8px;
}

.color-swatch {
  display: inline-block;
  width: 20px;
  height: 20px;
  border: 1px solid #ddd;
  border-radius: 3px;
}

.preview-section {
  margin-top: 20px;
}

.preview-section h4 {
  font-size: 13px;
  margin: 0 0 8px 0;
  color: #666;
  text-transform: uppercase;
}

.btn-edit-detail {
  width: 100%;
  padding: 10px;
  margin-top: 16px;
  background: #0066cc;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
}

.btn-edit-detail:hover {
  background: #0052a3;
}

.empty-state {
  display: flex;
  align-items: center;
  justify-content: center;
  color: #999;
  font-size: 14px;
}
</style>
