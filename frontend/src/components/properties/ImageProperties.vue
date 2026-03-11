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
    <h4>Image</h4>
    <div class="property-row">
      <label>Path</label>
      <input type="text" :value="element.properties.path" @input="emit('update', 'path', ($event.target as HTMLInputElement).value)" placeholder="Image path">
    </div>
    <div class="property-row">
      <label>Align</label>
      <select :value="element.properties.align || 'L'" @change="emit('update', 'align', ($event.target as HTMLSelectElement).value)">
        <option value="L">Left</option>
        <option value="C">Center</option>
        <option value="R">Right</option>
      </select>
    </div>
    <div class="property-row">
      <label>Condition</label>
      <input type="text" :value="element.properties.condition || ''" @input="emit('update', 'condition', ($event.target as HTMLInputElement).value)" placeholder="{{.ShowImage}}">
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

input,
select {
  padding: 6px 8px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 13px;
}

input:focus,
select:focus {
  outline: none;
  border-color: #0066cc;
}
</style>
