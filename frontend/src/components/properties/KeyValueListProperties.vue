<script setup lang="ts">
import type { KeyValueItem, TemplateElement, Style } from '../../types'

const props = defineProps<{
  element: TemplateElement
  styles: Style[]
}>()

const emit = defineEmits<{
  update: [key: string, value: any]
}>()

const getItems = (): KeyValueItem[] => {
  return (props.element.properties.items as KeyValueItem[] | undefined) || []
}

const addItem = () => {
  emit('update', 'items', [...getItems(), { key: 'Key', value: 'Value' }])
}

const updateItem = (index: number, key: 'key' | 'value', value: string) => {
  emit('update', 'items', getItems().map((item, itemIndex) => itemIndex === index ? { ...item, [key]: value } : item))
}

const removeItem = (index: number) => {
  emit('update', 'items', getItems().filter((_, itemIndex) => itemIndex !== index))
}
</script>

<template>
  <div class="section">
    <h4>Key-Value List</h4>
    <div class="property-row">
      <label>Style</label>
      <select :value="element.properties.style || ''" @change="emit('update', 'style', ($event.target as HTMLSelectElement).value)">
        <option value="">None</option>
        <option v-for="style in styles" :key="style.name" :value="style.name">{{ style.name }}</option>
      </select>
    </div>
    <div class="property-row">
      <label>Condition</label>
      <input type="text" :value="element.properties.condition || ''" @input="emit('update', 'condition', ($event.target as HTMLInputElement).value)" placeholder="{{.ShowDetails}}">
    </div>
    <div class="property-row">
      <label>Key Width (mm)</label>
      <input type="number" :value="element.properties.keyWidth || 40" @input="emit('update', 'keyWidth', Number(($event.target as HTMLInputElement).value))" min="10" max="90">
    </div>
    <div class="property-row">
      <label>Value Width (mm, 0 = auto)</label>
      <input type="number" :value="element.properties.valueWidth || 0" @input="emit('update', 'valueWidth', Number(($event.target as HTMLInputElement).value))" min="0">
    </div>
    <div class="property-row">
      <label>Value Align</label>
      <select :value="element.properties.valueAlign || 'L'" @change="emit('update', 'valueAlign', ($event.target as HTMLSelectElement).value)">
        <option value="L">Left</option>
        <option value="C">Center</option>
        <option value="R">Right</option>
      </select>
    </div>
    <div class="items-section">
      <div class="items-header">
        <label>Items</label>
        <button type="button" class="add-btn" @click="addItem">+ Add Item</button>
      </div>
      <div class="items-hint">Export uses inline key/value items. Legacy data-source binding is no longer exported.</div>
      <div v-for="(item, index) in getItems()" :key="index" class="item-editor">
        <div class="property-row">
          <label>Key</label>
          <input type="text" :value="item.key" @input="updateItem(index, 'key', ($event.target as HTMLInputElement).value)">
        </div>
        <div class="property-row">
          <label>Value</label>
          <input type="text" :value="item.value" @input="updateItem(index, 'value', ($event.target as HTMLInputElement).value)">
        </div>
        <button type="button" class="remove-btn" @click="removeItem(index)">Remove</button>
      </div>
    </div>
    <div class="property-row">
      <label>Spacing After (mm)</label>
      <input type="number" :value="element.properties.spacingAfter || 0" @input="emit('update', 'spacingAfter', Number(($event.target as HTMLInputElement).value))">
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

input,
select {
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

.items-section {
  margin-bottom: 10px;
}

.items-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.items-hint {
  font-size: 11px;
  color: #888;
  margin-bottom: 8px;
}

.item-editor {
  border: 1px solid #eee;
  border-radius: 6px;
  padding: 10px;
  margin-bottom: 8px;
}

.add-btn,
.remove-btn {
  border: 1px solid #ddd;
  background: #f8f8f8;
  border-radius: 4px;
  padding: 6px 8px;
  font-size: 12px;
  cursor: pointer;
}

.remove-btn {
  margin-top: 4px;
}
</style>
