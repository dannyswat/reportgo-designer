<script setup lang="ts">
import { ref, watch } from 'vue'
import type { TemplateElement } from '../../types'

const props = defineProps<{
  element: TemplateElement
}>()

const emit = defineEmits<{
  update: [key: 'x' | 'y' | 'width' | 'height', value: number]
}>()

const autoX = ref(props.element.properties?.autoX || false)
const autoY = ref(props.element.properties?.autoY || false)

watch(autoX, (value) => {
  emit('update', 'x', value ? -1 : props.element.x)
})

watch(autoY, (value) => {
  emit('update', 'y', value ? -1 : props.element.y)
})
</script>

<template>
  <div class="section">
    <h4>Position & Size</h4>
    <div class="property-rows">
      <div class="property-row-with-checkbox">
        <label>X</label>
        <input 
          type="number" 
          :value="element.x" 
          :disabled="autoX"
          @input="emit('update', 'x', Number(($event.target as HTMLInputElement).value))">
        <label class="checkbox-label">
          <input type="checkbox" v-model="autoX">
          Auto
        </label>
      </div>
      <div class="property-row-with-checkbox">
        <label>Y</label>
        <input 
          type="number" 
          :value="element.y" 
          :disabled="autoY"
          @input="emit('update', 'y', Number(($event.target as HTMLInputElement).value))">
        <label class="checkbox-label">
          <input type="checkbox" v-model="autoY">
          Auto
        </label>
      </div>
      <div class="property-grid">
        <label>Width</label>
        <input type="number" :value="element.width" @input="emit('update', 'width', Number(($event.target as HTMLInputElement).value))">
        <label>Height</label>
        <input type="number" :value="element.height" @input="emit('update', 'height', Number(($event.target as HTMLInputElement).value))">
      </div>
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

.property-rows {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.property-row-with-checkbox {
  display: grid;
  grid-template-columns: 50px 1fr auto;
  gap: 8px;
  align-items: center;
}

.checkbox-label {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 11px;
  white-space: nowrap;
  cursor: pointer;
}

.checkbox-label input[type="checkbox"] {
  width: auto;
  margin: 0;
  cursor: pointer;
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

input:disabled {
  background: #f5f5f5;
  color: #999;
  cursor: not-allowed;
}
</style>
