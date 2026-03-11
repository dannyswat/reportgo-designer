<script setup lang="ts">
import type { RGBColor, TableColumn, TemplateElement, Style } from '../../types'

const props = defineProps<{
  element: TemplateElement
  styles: Style[]
}>()

const emit = defineEmits<{
  update: [key: string, value: any]
}>()

// Initialize columns if not exists
if (!props.element.properties.columns) {
  emit('update', 'columns', [
    { header: 'Column 1', field: 'field1', width: 40, align: 'L', format: '' }
  ])
}

const addColumn = () => {
  const columns = [...((props.element.properties.columns as TableColumn[] | undefined) || [])]
  columns.push({
    header: `Column ${columns.length + 1}`,
    field: `field${columns.length + 1}`,
    width: 40,
    align: 'L',
    format: ''
  })
  emit('update', 'columns', columns)
}

const removeColumn = (index: number) => {
  const columns = [...((props.element.properties.columns as TableColumn[] | undefined) || [])]
  columns.splice(index, 1)
  emit('update', 'columns', columns)
}

const updateColumn = (index: number, key: keyof TableColumn, value: string | number) => {
  const columns = [...((props.element.properties.columns as TableColumn[] | undefined) || [])]
  columns[index] = { ...columns[index], [key]: value }
  emit('update', 'columns', columns)
}

const parseColor = (color: string) => {
  if (!color || color === 'transparent') return null
  const hex = color.replace('#', '')
  const r = parseInt(hex.substring(0, 2), 16)
  const g = parseInt(hex.substring(2, 4), 16)
  const b = parseInt(hex.substring(4, 6), 16)
  return { r, g, b }
}

const colorToHex = (color: RGBColor | null | undefined) => {
  if (!color) return ''
  const { r, g, b } = color
  return `#${r.toString(16).padStart(2, '0')}${g.toString(16).padStart(2, '0')}${b.toString(16).padStart(2, '0')}`
}

const updateAlternateRowColor = (value: string) => {
  const color = parseColor(value)
  emit('update', 'alternateRowColor', color)
}
</script>

<template>
  <div class="table-properties">
    <div class="section">
      <h4>Data</h4>
      <div class="property-row">
        <label>Data Source</label>
        <input 
          type="text" 
          :value="element.properties.dataSource" 
          @input="emit('update', 'dataSource', ($event.target as HTMLInputElement).value)" 
          placeholder="{{.DataField}}"
        >
      </div>
      <div class="property-row">
        <label>Condition</label>
        <input 
          type="text" 
          :value="element.properties.condition || ''" 
          @input="emit('update', 'condition', ($event.target as HTMLInputElement).value)" 
          placeholder="{{.ShowTable}}"
        >
      </div>
      <div class="property-hint">Canvas preview uses sample rows only. Export uses the configured data source and column fields.</div>
    </div>

    <div class="section">
      <h4>Styles</h4>
      <div class="property-row">
        <label>Header Style</label>
        <select 
          :value="element.properties.headerStyle || ''" 
          @change="emit('update', 'headerStyle', ($event.target as HTMLSelectElement).value)"
        >
          <option value="">None</option>
          <option v-for="style in styles" :key="style.name" :value="style.name">
            {{ style.name }}
          </option>
        </select>
      </div>
      <div class="property-row">
        <label>Cell Style</label>
        <select 
          :value="element.properties.cellStyle || ''" 
          @change="emit('update', 'cellStyle', ($event.target as HTMLSelectElement).value)"
        >
          <option value="">None</option>
          <option v-for="style in styles" :key="style.name" :value="style.name">
            {{ style.name }}
          </option>
        </select>
      </div>
    </div>

    <div class="section">
      <h4>Appearance</h4>
      <div class="property-row">
        <label class="checkbox-label">
          <input 
            type="checkbox" 
            :checked="element.properties.border ?? true" 
            @change="emit('update', 'border', ($event.target as HTMLInputElement).checked)"
          >
          Show Borders
        </label>
      </div>
      <div class="property-row">
        <label>Alternate Row Color</label>
        <input 
          type="color" 
          :value="colorToHex(element.properties.alternateRowColor)" 
          @input="updateAlternateRowColor(($event.target as HTMLInputElement).value)"
        >
        <button 
          v-if="element.properties.alternateRowColor" 
          class="clear-btn" 
          @click="emit('update', 'alternateRowColor', null)"
        >
          Clear
        </button>
      </div>
      <div class="property-row">
        <label>Spacing After (mm)</label>
        <input 
          type="number" 
          :value="element.properties.spacingAfter || 0" 
          @input="emit('update', 'spacingAfter', parseFloat(($event.target as HTMLInputElement).value) || 0)"
          step="1"
          min="0"
        >
      </div>
    </div>

    <div class="section">
      <div class="section-header">
        <h4>Columns</h4>
        <button class="add-btn" @click="addColumn">+ Add Column</button>
      </div>
      
      <div v-for="(column, index) in element.properties.columns" :key="index" class="column-editor">
        <div class="column-header">
          <span class="column-number">Column {{ index + 1 }}</span>
          <button class="remove-btn" @click="removeColumn(index)" :disabled="(element.properties.columns?.length || 0) <= 1">
            ×
          </button>
        </div>
        
        <div class="property-row">
          <label>Header</label>
          <input 
            type="text" 
            :value="column.header" 
            @input="updateColumn(index, 'header', ($event.target as HTMLInputElement).value)"
          >
        </div>
        
        <div class="property-row">
          <label>Field</label>
          <input 
            type="text" 
            :value="column.field" 
            @input="updateColumn(index, 'field', ($event.target as HTMLInputElement).value)"
            placeholder="fieldName"
          >
        </div>
        
        <div class="property-row">
          <label>Width (mm)</label>
          <div class="width-control">
            <input 
              type="number" 
              :value="column.width" 
              @input="updateColumn(index, 'width', parseFloat(($event.target as HTMLInputElement).value) || 40)"
              step="1"
              min="10"
              :disabled="column.width === -1"
            >
            <label class="auto-checkbox">
              <input 
                type="checkbox" 
                :checked="column.width === -1"
                @change="updateColumn(index, 'width', ($event.target as HTMLInputElement).checked ? -1 : 40)"
              >
              <span>Auto</span>
            </label>
          </div>
        </div>
        
        <div class="property-row">
          <label>Align</label>
          <select 
            :value="column.align || 'L'" 
            @change="updateColumn(index, 'align', ($event.target as HTMLSelectElement).value)"
          >
            <option value="L">Left</option>
            <option value="C">Center</option>
            <option value="R">Right</option>
          </select>
        </div>
        
        <div class="property-row">
          <label>Format</label>
          <select 
            :value="column.format || ''" 
            @change="updateColumn(index, 'format', ($event.target as HTMLSelectElement).value)"
          >
            <option value="">None</option>
            <option value="currency">Currency</option>
            <option value="number">Number</option>
            <option value="date">Date</option>
          </select>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.table-properties {
  overflow-y: auto;
  max-height: 100%;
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

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.property-row {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-bottom: 10px;
  position: relative;
}

.property-row:last-child {
  margin-bottom: 0;
}

label {
  font-size: 12px;
  color: #666;
}

.property-hint {
  font-size: 11px;
  color: #888;
  margin-top: 2px;
}

.checkbox-label {
  flex-direction: row;
  align-items: center;
  gap: 8px;
  cursor: pointer;
}

.width-control {
  display: flex;
  gap: 8px;
  align-items: center;
}

.width-control input[type="number"] {
  flex: 1;
}

.auto-checkbox {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 11px;
  color: #666;
  cursor: pointer;
  white-space: nowrap;
}

.auto-checkbox input[type="checkbox"] {
  margin: 0;
  cursor: pointer;
}

.width-control input[type="number"]:disabled {
  background: #f0f0f0;
  color: #999;
  cursor: not-allowed;
}

input[type="text"],
input[type="number"],
select {
  padding: 6px 8px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 13px;
}

input[type="color"] {
  height: 32px;
  border: 1px solid #ddd;
  border-radius: 4px;
  cursor: pointer;
}

input:focus,
select:focus {
  outline: none;
  border-color: #0066cc;
}

.add-btn {
  padding: 4px 10px;
  background: #0066cc;
  color: white;
  border: none;
  border-radius: 4px;
  font-size: 11px;
  cursor: pointer;
  font-weight: 500;
}

.add-btn:hover {
  background: #0052a3;
}

.clear-btn {
  padding: 4px 8px;
  background: #dc3545;
  color: white;
  border: none;
  border-radius: 4px;
  font-size: 11px;
  cursor: pointer;
  margin-top: 4px;
}

.clear-btn:hover {
  background: #c82333;
}

.column-editor {
  background: #f8f9fa;
  border: 1px solid #e0e0e0;
  border-radius: 6px;
  padding: 12px;
  margin-bottom: 12px;
}

.column-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
  padding-bottom: 8px;
  border-bottom: 1px solid #d0d0d0;
}

.column-number {
  font-size: 12px;
  font-weight: 600;
  color: #333;
}

.remove-btn {
  width: 24px;
  height: 24px;
  background: #dc3545;
  color: white;
  border: none;
  border-radius: 50%;
  font-size: 18px;
  line-height: 1;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0;
}

.remove-btn:hover:not(:disabled) {
  background: #c82333;
}

.remove-btn:disabled {
  background: #ccc;
  cursor: not-allowed;
}
</style>
