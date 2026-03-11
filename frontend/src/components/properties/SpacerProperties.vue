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
    <h4>Spacer</h4>
    <div class="property-row">
      <label>Height (mm)</label>
      <input type="number" :value="element.properties.height || 10" @input="emit('update', 'height', Number(($event.target as HTMLInputElement).value))" min="0" step="1">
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

label { font-size: 12px; color: #666; }

input {
  padding: 6px 8px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 13px;
}

input:focus {
  outline: none;
  border-color: #0066cc;
}
</style>
