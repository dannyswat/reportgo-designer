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
    <h4>List</h4>
    <div class="property-row">
      <label>Items Source</label>
      <input type="text" :value="element.properties.items" @input="emit('update', 'items', ($event.target as HTMLInputElement).value)" placeholder="{{.Items}}">
    </div>
    <div class="property-row">
      <label>Bullet Style</label>
      <select :value="element.properties.bullet || '•'" @change="emit('update', 'bullet', ($event.target as HTMLSelectElement).value)">
        <option value="•">Bullet (•)</option>
        <option value="-">Dash (-)</option>
        <option value="*">Asterisk (*)</option>
        <option value="→">Arrow (→)</option>
        <option value="">None</option>
      </select>
    </div>
    <div class="property-row">
      <label>Indent (mm)</label>
      <input type="number" :value="element.properties.indent || 10" @input="emit('update', 'indent', Number(($event.target as HTMLInputElement).value))">
    </div>
    <div class="property-row">
      <label>Style</label>
      <select :value="element.properties.style || ''" @change="emit('update', 'style', ($event.target as HTMLSelectElement).value)">
        <option value="">None</option>
        <option v-for="style in styles" :key="style.name" :value="style.name">{{ style.name }}</option>
      </select>
      <div v-if="selectedStyle" class="style-preview" :style="previewStyle">
        <div class="preview-label">Preview:</div>
        <span :style="{ marginLeft: `${element.properties.indent || 10}px` }">
          {{ element.properties.bullet || '•' }} Sample List Item
        </span>
      </div>
    </div>
    <div class="property-row">
      <label>Spacing After (mm)</label>
      <input type="number" :value="element.properties.spacingAfter || 0" @input="emit('update', 'spacingAfter', Number(($event.target as HTMLInputElement).value))">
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

input, select {
  padding: 6px 8px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 13px;
}

input:focus, select:focus {
  outline: none;
  border-color: #0066cc;
}

input[type="number"] {
  width: 100%;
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
}
</style>
