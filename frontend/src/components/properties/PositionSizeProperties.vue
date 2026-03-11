<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import type { TemplateData, TemplateElement } from '../../types'

const props = defineProps<{
  element: TemplateElement
  template: TemplateData | null
}>()

const emit = defineEmits<{
  update: [key: 'x' | 'y' | 'width' | 'height', value: number]
}>()

const autoX = ref(props.element.x === -1)
const autoY = ref(props.element.y === -1)
const autoWidth = ref(props.element.width === -1)
const autoHeight = ref(props.element.height === -1)

// Calculate full width based on page size and margins
const calculateFullWidth = () => {
  // A4 width in mm
  const pageWidth = 210
  // Get margins from template (default to 15mm if not set)
  const leftMargin = props.template?.document?.margins?.left || 15
  const rightMargin = props.template?.document?.margins?.right || 15
  return pageWidth - leftMargin - rightMargin
}

watch(autoX, (value) => {
  emit('update', 'x', value ? -1 : 0)
})

watch(autoY, (value) => {
  emit('update', 'y', value ? -1 : 0)
})

watch(autoWidth, (value) => {
  emit('update', 'width', value ? -1 : 100)
})

watch(autoHeight, (value) => {
  emit('update', 'height', value ? -1 : 20)
})

const setFullWidth = () => {
  const fullWidth = calculateFullWidth()
  emit('update', 'width', fullWidth)
}
</script>

<template>
  <div class="section">
    <h4>Position & Size</h4>
    <div class="property-rows">
      <div class="property-row-with-checkbox">
        <label>X (mm)</label>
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
        <label>Y (mm)</label>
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
      <div class="property-row-with-checkbox">
        <label>Width (mm)</label>
        <input 
          type="number" 
          :value="element.width" 
          :disabled="autoWidth"
          @input="emit('update', 'width', Number(($event.target as HTMLInputElement).value))">
        <div class="checkbox-group">
          <label class="checkbox-label">
            <input type="checkbox" v-model="autoWidth">
            Auto
          </label>
          <button 
            class="full-width-btn" 
            @click="setFullWidth"
            :class="{ active: element.width === calculateFullWidth() }"
            title="Full Width (Page Width - Margins)"
          >
            Full
          </button>
        </div>
      </div>
      <div class="property-row-with-checkbox">
        <label>Height (mm)</label>
        <input 
          type="number" 
          :value="element.height" 
          :disabled="autoHeight"
          @input="emit('update', 'height', Number(($event.target as HTMLInputElement).value))">
        <label class="checkbox-label">
          <input type="checkbox" v-model="autoHeight">
          Auto
        </label>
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
  grid-template-columns: 70px 1fr auto;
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

.checkbox-group {
  display: flex;
  align-items: center;
  gap: 6px;
}

.full-width-btn {
  padding: 4px 10px;
  background: #f5f5f5;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 11px;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.2s;
  font-weight: 500;
}

.full-width-btn:hover {
  background: #e8e8e8;
  border-color: #bbb;
}

.full-width-btn.active {
  background: #0066cc;
  color: white;
  border-color: #0066cc;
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
