<script setup lang="ts">
import { computed } from 'vue'
import type { TemplateElement, Style } from '../../types'

const props = defineProps<{
  element: TemplateElement
  styles: Style[]
}>()

const emit = defineEmits<{
  update: [key: string, value: any]
}>()

const selectedStyle = computed(() => {
  const styleName = props.element.properties.style
  if (!styleName) return null
  return props.styles.find(s => s.name === styleName)
})

const previewStyle = computed(() => {
  const style = selectedStyle.value
  if (!style) return {}
  
  const align = style.align === 'C' ? 'center' : style.align === 'R' ? 'right' : 'left'
  
  return {
    fontFamily: style.fontFamily || 'Arial',
    fontSize: `${style.fontSize || 10}pt`,
    fontWeight: style.fontStyle?.includes('B') ? 'bold' : 'normal',
    fontStyle: style.fontStyle?.includes('I') ? 'italic' : 'normal',
    color: style.textColor || '#000000',
    backgroundColor: style.fillColor || 'transparent',
    textAlign: align as 'left' | 'center' | 'right',
    lineHeight: style.lineHeight || 1.2
  }
})
</script>

<template>
  <div class="section">
    <h4>Text</h4>
    <div class="property-row">
      <label>Content</label>
      <textarea :value="element.properties.content" @input="emit('update', 'content', ($event.target as HTMLTextAreaElement).value)"></textarea>
    </div>
    <div class="property-row">
      <label>Style</label>
      <select :value="element.properties.style || ''" @change="emit('update', 'style', ($event.target as HTMLSelectElement).value)">
        <option value="">None</option>
        <option v-for="style in styles" :key="style.name" :value="style.name">{{ style.name }}</option>
      </select>
      <div v-if="selectedStyle" class="style-preview" :style="previewStyle">
        <div class="preview-label">Preview:</div>
        {{ element.properties.content || 'Sample Text' }}
      </div>
    </div>
    <div class="property-row">
      <label>Font Size</label>
      <input type="number" :value="element.properties.fontSize" @input="emit('update', 'fontSize', Number(($event.target as HTMLInputElement).value))">
    </div>
    <div class="property-row">
      <label>Align</label>
      <select :value="element.properties.align" @change="emit('update', 'align', ($event.target as HTMLSelectElement).value)">
        <option value="L">Left</option>
        <option value="C">Center</option>
        <option value="R">Right</option>
      </select>
    </div>
  </div>
</template>

<style scoped>
.section {
  padding: 12px;
  border-bottom: 1px solid #eee;
}

.section h4 {
  font-size: 11px;
  text-transform: uppercase;
  color: #666;
  margin-bottom: 10px;
  letter-spacing: 0.5px;
}

.property-row {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-bottom: 10px;
}

.property-row:last-child {
  margin-bottom: 0;
}

label {
  font-size: 12px;
  color: #666;
}

input, select, textarea {
  padding: 6px 8px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 13px;
}

input:focus, select:focus, textarea:focus {
  outline: none;
  border-color: #0066cc;
}

input[type="number"] {
  width: 100%;
}

textarea {
  min-height: 60px;
}

.style-preview {
  margin-top: 8px;
  padding: 12px;
  border: 1px solid #ddd;
  border-radius: 4px;
  background: #f9f9f9;
  min-height: 40px;
  word-wrap: break-word;
}

.preview-label {
  font-size: 10px;
  color: #999;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  margin-bottom: 6px;
  font-weight: normal !important;
  font-style: normal !important;
  text-align: left !important;
  resize: vertical;
}
</style>
