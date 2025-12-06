<script setup lang="ts">
import type { TemplateElement } from '../../types'

defineProps<{
  element: TemplateElement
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
      <input type="text" :value="element.properties.style" @input="emit('update', 'style', ($event.target as HTMLInputElement).value)" placeholder="Style name">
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
  resize: vertical;
}
</style>
