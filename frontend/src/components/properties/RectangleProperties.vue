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

input[type="color"] {
  padding: 2px;
  height: 32px;
  cursor: pointer;
  border: 1px solid #ddd;
  border-radius: 4px;
}

input:focus {
  outline: none;
  border-color: #0066cc;
}
</style>
