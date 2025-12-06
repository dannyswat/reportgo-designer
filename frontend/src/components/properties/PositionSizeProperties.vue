<script setup lang="ts">
import type { TemplateElement } from '../../types'

defineProps<{
  element: TemplateElement
}>()

const emit = defineEmits<{
  update: [key: 'x' | 'y' | 'width' | 'height', value: number]
}>()
</script>

<template>
  <div class="section">
    <h4>Position & Size</h4>
    <div class="property-grid">
      <label>X</label>
      <input type="number" :value="element.x" @input="emit('update', 'x', Number(($event.target as HTMLInputElement).value))">
      <label>Y</label>
      <input type="number" :value="element.y" @input="emit('update', 'y', Number(($event.target as HTMLInputElement).value))">
      <label>Width</label>
      <input type="number" :value="element.width" @input="emit('update', 'width', Number(($event.target as HTMLInputElement).value))">
      <label>Height</label>
      <input type="number" :value="element.height" @input="emit('update', 'height', Number(($event.target as HTMLInputElement).value))">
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

.property-grid {
  display: grid;
  grid-template-columns: 50px 1fr;
  gap: 8px;
  align-items: center;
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
  width: 100%;
}

input:focus {
  outline: none;
  border-color: #0066cc;
}
</style>
