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
    <h4>Key-Value List</h4>
    <div class="property-row">
      <label>Data Source</label>
      <input type="text" :value="element.properties.dataSource" @input="emit('update', 'dataSource', ($event.target as HTMLInputElement).value)" placeholder="{{.Data}}">
    </div>
    <div class="property-row">
      <label>Key Field</label>
      <input type="text" :value="element.properties.keyField || 'key'" @input="emit('update', 'keyField', ($event.target as HTMLInputElement).value)" placeholder="key">
    </div>
    <div class="property-row">
      <label>Value Field</label>
      <input type="text" :value="element.properties.valueField || 'value'" @input="emit('update', 'valueField', ($event.target as HTMLInputElement).value)" placeholder="value">
    </div>
    <div class="property-row">
      <label>Separator</label>
      <input type="text" :value="element.properties.separator || ':'" @input="emit('update', 'separator', ($event.target as HTMLInputElement).value)" placeholder=":">
    </div>
    <div class="property-row">
      <label>Key Width (mm)</label>
      <input type="number" :value="element.properties.keyWidth || 40" @input="emit('update', 'keyWidth', Number(($event.target as HTMLInputElement).value))" min="10" max="90">
    </div>
    <div class="property-row">
      <label>Style</label>
      <select :value="element.properties.style || ''" @change="emit('update', 'style', ($event.target as HTMLSelectElement).value)">
        <option value="">None</option>
        <option v-for="style in styles" :key="style.name" :value="style.name">{{ style.name }}</option>
      </select>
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

input {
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

select {
  padding: 6px 8px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 13px;
}
</style>
