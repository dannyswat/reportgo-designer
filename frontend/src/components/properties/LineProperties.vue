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
    <h4>Line</h4>
    <div class="property-row">
      <label>Color</label>
      <input type="color" :value="element.properties.color || '#000000'" @input="emit('update', 'color', ($event.target as HTMLInputElement).value)">
    </div>
    <div class="property-row">
      <label>Thickness (mm)</label>
      <input type="number" :value="element.properties.thickness || 1" @input="emit('update', 'thickness', Number(($event.target as HTMLInputElement).value))" min="0.1" max="10" step="0.1">
    </div>
    <div class="property-row">
      <label>Style</label>
      <select :value="element.properties.lineStyle || 'solid'" @change="emit('update', 'lineStyle', ($event.target as HTMLSelectElement).value)">
        <option value="solid">Solid</option>
        <option value="dashed">Dashed</option>
        <option value="dotted">Dotted</option>
      </select>
    </div>
    <div class="property-row">
      <label>Opacity</label>
      <input type="range" :value="element.properties.opacity || 100" @input="emit('update', 'opacity', Number(($event.target as HTMLInputElement).value))" min="0" max="100">
      <span class="value-display">{{ element.properties.opacity || 100 }}%</span>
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

input[type="color"] {
  padding: 2px;
  height: 32px;
  cursor: pointer;
}

input[type="range"] {
  padding: 0;
}

.value-display {
  font-size: 11px;
  color: #666;
  text-align: right;
}
</style>
