<script setup lang="ts">
import { computed } from 'vue'

interface TemplateElement {
  id: string
  type: string
  x: number
  y: number
  width: number
  height: number
  properties: Record<string, any>
}

const props = defineProps<{
  element: TemplateElement | null
}>()

const emit = defineEmits<{
  update: [updates: Partial<TemplateElement>]
  delete: []
}>()

const updateProperty = (key: string, value: any) => {
  if (!props.element) return
  emit('update', {
    properties: { ...props.element.properties, [key]: value }
  })
}

const updatePosition = (key: 'x' | 'y' | 'width' | 'height', value: number) => {
  emit('update', { [key]: value })
}

const handleDelete = () => {
  emit('delete')
}

const elementLabel = computed(() => {
  if (!props.element) return ''
  const labels: Record<string, string> = {
    text: 'Text Element',
    image: 'Image Element',
    table: 'Table Element',
    list: 'List Element',
    keyValueList: 'Key-Value List',
    rectangle: 'Rectangle',
    line: 'Line'
  }
  return labels[props.element.type] || props.element.type
})
</script>

<template>
  <div class="property-panel">
    <template v-if="element">
      <div class="panel-header">
        <h3>{{ elementLabel }}</h3>
        <button class="delete-btn" @click="handleDelete" title="Delete">🗑️</button>
      </div>
      
      <!-- Position & Size -->
      <div class="section">
        <h4>Position & Size</h4>
        <div class="property-grid">
          <label>X</label>
          <input type="number" :value="element.x" @input="updatePosition('x', Number(($event.target as HTMLInputElement).value))">
          <label>Y</label>
          <input type="number" :value="element.y" @input="updatePosition('y', Number(($event.target as HTMLInputElement).value))">
          <label>Width</label>
          <input type="number" :value="element.width" @input="updatePosition('width', Number(($event.target as HTMLInputElement).value))">
          <label>Height</label>
          <input type="number" :value="element.height" @input="updatePosition('height', Number(($event.target as HTMLInputElement).value))">
        </div>
      </div>
      
      <!-- Text Properties -->
      <template v-if="element.type === 'text'">
        <div class="section">
          <h4>Text</h4>
          <div class="property-row">
            <label>Content</label>
            <textarea :value="element.properties.content" @input="updateProperty('content', ($event.target as HTMLTextAreaElement).value)"></textarea>
          </div>
          <div class="property-row">
            <label>Style</label>
            <input type="text" :value="element.properties.style" @input="updateProperty('style', ($event.target as HTMLInputElement).value)" placeholder="Style name">
          </div>
          <div class="property-row">
            <label>Font Size</label>
            <input type="number" :value="element.properties.fontSize" @input="updateProperty('fontSize', Number(($event.target as HTMLInputElement).value))">
          </div>
          <div class="property-row">
            <label>Align</label>
            <select :value="element.properties.align" @change="updateProperty('align', ($event.target as HTMLSelectElement).value)">
              <option value="L">Left</option>
              <option value="C">Center</option>
              <option value="R">Right</option>
            </select>
          </div>
        </div>
      </template>
      
      <!-- Image Properties -->
      <template v-if="element.type === 'image'">
        <div class="section">
          <h4>Image</h4>
          <div class="property-row">
            <label>Path</label>
            <input type="text" :value="element.properties.path" @input="updateProperty('path', ($event.target as HTMLInputElement).value)" placeholder="Image path">
          </div>
        </div>
      </template>
      
      <!-- Rectangle Properties -->
      <template v-if="element.type === 'rectangle'">
        <div class="section">
          <h4>Appearance</h4>
          <div class="property-row">
            <label>Fill Color</label>
            <input type="color" :value="element.properties.fillColor" @input="updateProperty('fillColor', ($event.target as HTMLInputElement).value)">
          </div>
          <div class="property-row">
            <label>Border Color</label>
            <input type="color" :value="element.properties.borderColor" @input="updateProperty('borderColor', ($event.target as HTMLInputElement).value)">
          </div>
        </div>
      </template>
      
      <!-- Table Properties -->
      <template v-if="element.type === 'table'">
        <div class="section">
          <h4>Data</h4>
          <div class="property-row">
            <label>Data Source</label>
            <input type="text" :value="element.properties.dataSource" @input="updateProperty('dataSource', ($event.target as HTMLInputElement).value)" placeholder="{{.DataField}}">
          </div>
        </div>
      </template>
      
    </template>
    <template v-else>
      <div class="no-selection">
        <p>Select an element to view its properties</p>
      </div>
    </template>
  </div>
</template>

<style scoped>
.property-panel {
  width: 260px;
  background: #fff;
  border-left: 1px solid #ddd;
  overflow-y: auto;
}

.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px;
  background: #f5f5f5;
  border-bottom: 1px solid #ddd;
}

.panel-header h3 {
  font-size: 14px;
  font-weight: 600;
  color: #333;
}

.delete-btn {
  background: none;
  border: none;
  font-size: 16px;
  cursor: pointer;
  padding: 4px;
  border-radius: 4px;
}

.delete-btn:hover {
  background: #fee;
}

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

input[type="color"] {
  padding: 2px;
  height: 32px;
  cursor: pointer;
}

textarea {
  min-height: 60px;
  resize: vertical;
}

.no-selection {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 200px;
  color: #999;
  font-size: 13px;
}
</style>
