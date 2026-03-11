<script setup lang="ts">
import type { TemplateElement, Style } from '../../types'

const props = defineProps<{
  element: TemplateElement
  styles: Style[]
}>()

const emit = defineEmits<{
  update: [key: string, value: any]
}>()

interface ColChild {
  id: string
  type: string
  x: number
  y: number
  width: number
  height: number
  properties: Record<string, any>
}

interface GridColumn {
  elements: ColChild[]
}

const columns = (): GridColumn[] => {
  return (props.element.properties.columns as GridColumn[]) || []
}

const setColumnCount = (count: number) => {
  const safeCount = Math.max(1, Math.min(12, count))
  const current = columns()
  const next = Array.from({ length: safeCount }, (_, index) => current[index] || { elements: [] })
  emit('update', 'columnCount', safeCount)
  emit('update', 'columns', next)
}

const removeColumn = (index: number) => {
  const list = [...columns()]
  list.splice(index, 1)
  emit('update', 'columnCount', Math.max(1, list.length))
  emit('update', 'columns', list)
}

const addColElement = (colIndex: number, type: string) => {
  const list = columns().map((col, i) => {
    if (i !== colIndex) return col
    const newElem: ColChild = {
      id: `col_elem_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
      type, x: -1, y: -1, width: -1, height: -1,
      properties: type === 'text'
        ? { content: 'Text', style: '', align: 'L', wrap: false, condition: '', spacingAfter: 0 }
        : type === 'image'
          ? { path: '', align: 'L', condition: '', spacingAfter: 0 }
          : { condition: '', spacingAfter: 0 }
    }
    return { elements: [...col.elements, newElem] }
  })
  emit('update', 'columns', list)
}

const removeColElement = (colIndex: number, elemIndex: number) => {
  const list = columns().map((col, i) => {
    if (i !== colIndex) return col
    const elems = [...col.elements]
    elems.splice(elemIndex, 1)
    return { elements: elems }
  })
  emit('update', 'columns', list)
}

const updateColElement = (colIndex: number, elemIndex: number, key: string, value: any) => {
  const list = columns().map((col, i) => {
    if (i !== colIndex) return col
    const elems = col.elements.map((el, j) => {
      if (j !== elemIndex) return el
      return { ...el, properties: { ...el.properties, [key]: value } }
    })
    return { elements: elems }
  })
  emit('update', 'columns', list)
}
</script>

<template>
  <div class="section">
    <h4>Row Grid</h4>
    <div class="property-row">
      <label>Column Count</label>
      <input type="number" :value="element.properties.columnCount || 2" @input="setColumnCount(Number(($event.target as HTMLInputElement).value))" min="1" max="12" step="1">
    </div>
    <div class="property-row">
      <label>Condition</label>
      <input type="text" :value="element.properties.condition || ''" @input="emit('update', 'condition', ($event.target as HTMLInputElement).value)" placeholder="{{.ShowGrid}}">
    </div>
    <div class="property-row">
      <label>Spacing After (mm)</label>
      <input type="number" :value="element.properties.spacingAfter || 0" @input="emit('update', 'spacingAfter', Number(($event.target as HTMLInputElement).value))" min="0" step="1">
    </div>

    <div class="children-header">
      <h4>Columns</h4>
      <span class="helper-text">Drag from the toolbox into any preview column, or add/edit here.</span>
    </div>
    <div v-if="columns().length === 0" class="empty-message">No columns. Add at least one column.</div>
    <div v-for="(col, colIndex) in columns()" :key="colIndex" class="col-card">
      <div class="col-header">
        <span class="col-title">Column {{ colIndex + 1 }}</span>
        <div class="col-actions">
          <button class="icon-btn delete" @click="removeColumn(colIndex)" title="Remove Column">×</button>
        </div>
      </div>
      <div class="col-elements">
        <div v-for="(elem, elemIndex) in col.elements" :key="elem.id" class="elem-row">
          <span class="elem-type">{{ elem.type === 'text' ? '📝' : elem.type === 'image' ? '🖼️' : '📦' }} {{ elem.type }}</span>
          <template v-if="elem.type === 'text'">
            <input class="compact-input" type="text" :value="elem.properties.content || ''" @input="updateColElement(colIndex, elemIndex, 'content', ($event.target as HTMLInputElement).value)" placeholder="Content">
          </template>
          <template v-else-if="elem.type === 'image'">
            <input class="compact-input" type="text" :value="elem.properties.path || ''" @input="updateColElement(colIndex, elemIndex, 'path', ($event.target as HTMLInputElement).value)" placeholder="Path">
          </template>
          <button class="icon-btn delete" @click="removeColElement(colIndex, elemIndex)" title="Remove">×</button>
        </div>
        <div class="add-col-elements">
          <button class="small-btn" @click="addColElement(colIndex, 'text')">+ Text</button>
          <button class="small-btn" @click="addColElement(colIndex, 'image')">+ Image</button>
        </div>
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

.property-row {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-bottom: 10px;
}

label { font-size: 12px; color: #666; }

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

.children-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 8px;
  margin-bottom: 8px;
  gap: 8px;
}

.helper-text {
  font-size: 11px;
  color: #888;
  text-align: right;
}

.small-btn {
  padding: 3px 8px;
  font-size: 11px;
  border: 1px solid #ccc;
  border-radius: 3px;
  background: #f8f8f8;
  cursor: pointer;
}

.small-btn:hover { background: #eee; }

.empty-message {
  color: #999;
  font-size: 12px;
  font-style: italic;
  padding: 8px 0;
}

.col-card {
  border: 1px solid #ddd;
  border-radius: 4px;
  padding: 8px;
  margin-bottom: 8px;
  background: #fafafa;
}

.col-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.col-title {
  font-size: 12px;
  font-weight: 600;
}

.col-actions { display: flex; gap: 2px; }

.col-elements { padding-left: 4px; }

.elem-row {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-bottom: 6px;
}

.elem-type {
  font-size: 11px;
  white-space: nowrap;
  min-width: 50px;
}

.compact-input {
  flex: 1;
  padding: 4px 6px;
  font-size: 12px;
  min-width: 0;
}

.add-col-elements {
  display: flex;
  gap: 4px;
  margin-top: 4px;
}

.icon-btn {
  width: 22px;
  height: 22px;
  border: 1px solid #ccc;
  border-radius: 3px;
  background: white;
  cursor: pointer;
  font-size: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.icon-btn:hover { background: #eee; }
.icon-btn.delete:hover { background: #fee; color: #c00; }
</style>
