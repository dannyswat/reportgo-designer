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
    <h4>Appearance</h4>
    <div class="property-row">
      <label>Fill Color</label>
      <input type="color" :value="element.properties.fillColor" @input="emit('update', 'fillColor', ($event.target as HTMLInputElement).value)">
    </div>
    <div class="property-row">
      <label>Border Color</label>
      <input type="color" :value="element.properties.borderColor" @input="emit('update', 'borderColor', ($event.target as HTMLInputElement).value)">
    </div>
    <div class="property-row">
      <label>Border Width (mm)</label>
      <input type="number" :value="element.properties.borderWidth || 1" @input="emit('update', 'borderWidth', Number(($event.target as HTMLInputElement).value))" min="0" step="0.1">
    </div>
    <div class="property-row">
      <label>Corner Radius (mm)</label>
      <input type="number" :value="element.properties.radius || 0" @input="emit('update', 'radius', Number(($event.target as HTMLInputElement).value))" min="0" step="0.5">
    </div>
    <div class="property-row">
      <label>Condition</label>
      <input type="text" :value="element.properties.condition || ''" @input="emit('update', 'condition', ($event.target as HTMLInputElement).value)" placeholder="{{.ShowBox}}">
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

input[type="color"],
input[type="number"],
input[type="text"] {
  padding: 6px 8px;
  border: 1px solid #ddd;
  border-radius: 4px;
}

input[type="color"] {
  height: 32px;
  cursor: pointer;
}

input:focus {
  outline: none;
  border-color: #0066cc;
}
</style>
