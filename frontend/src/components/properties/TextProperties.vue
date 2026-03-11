<script setup lang="ts">
import type { TemplateElement, Style } from '../../types'

defineProps<{
  element: TemplateElement
  styles: Style[]
}>()

const emit = defineEmits<{
  update: [key: string, value: any]
}>()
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
    </div>
    <div class="property-row">
      <label>Align</label>
      <select :value="element.properties.align || 'L'" @change="emit('update', 'align', ($event.target as HTMLSelectElement).value)">
        <option value="L">Left</option>
        <option value="C">Center</option>
        <option value="R">Right</option>
      </select>
    </div>
    <div class="property-row checkbox-row">
      <label class="checkbox-label">
        <input type="checkbox" :checked="element.properties.wrap || false" @change="emit('update', 'wrap', ($event.target as HTMLInputElement).checked)">
        Wrap Text
      </label>
    </div>
    <div class="property-row">
      <label>Condition</label>
      <input type="text" :value="element.properties.condition || ''" @input="emit('update', 'condition', ($event.target as HTMLInputElement).value)" placeholder="{{.ShowText}}">
    </div>
    <div class="property-row">
      <label>Spacing After (mm)</label>
      <input type="number" :value="element.properties.spacingAfter || 0" @input="emit('update', 'spacingAfter', Number(($event.target as HTMLInputElement).value))" min="0" step="1">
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

.checkbox-row {
  margin-top: 2px;
}

.checkbox-label {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
}

.checkbox-label input[type="checkbox"] {
  width: auto;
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
