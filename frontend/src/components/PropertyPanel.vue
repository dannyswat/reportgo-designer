<script setup lang="ts">
import { computed } from 'vue'
import type { TemplateData, TemplateElement, Style } from '../types'
import {
  PositionSizeProperties,
  TextProperties,
  ImageProperties,
  RectangleProperties,
  TableProperties,
  ListProperties,
  KeyValueListProperties,
  LineProperties,
  RowProperties,
  RowGridProperties,
  SpacerProperties,
  PageBreakProperties
} from './properties'

const props = defineProps<{
  element: TemplateElement | null
  template: TemplateData | null
  styles: Style[]
  showPositionSize?: boolean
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
    line: 'Line',
    row: 'Row',
    rowgrid: 'Row Grid',
    spacer: 'Spacer',
    pageBreak: 'Page Break'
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
      <PositionSizeProperties v-if="showPositionSize !== false" :element="element" :template="template" @update="updatePosition" />
      
      <!-- Text Properties -->
      <TextProperties v-if="element.type === 'text'" :element="element" :styles="styles" @update="updateProperty" />
      
      <!-- Image Properties -->
      <ImageProperties v-if="element.type === 'image'" :element="element" @update="updateProperty" />
      
      <!-- Rectangle Properties -->
      <RectangleProperties v-if="element.type === 'rectangle'" :element="element" @update="updateProperty" />
      
      <!-- Table Properties -->
      <TableProperties v-if="element.type === 'table'" :element="element" :styles="styles" @update="updateProperty" />
      
      <!-- List Properties -->
      <ListProperties v-if="element.type === 'list'" :element="element" :styles="styles" @update="updateProperty" />
      
      <!-- Key-Value List Properties -->
      <KeyValueListProperties v-if="element.type === 'keyValueList'" :element="element" :styles="styles" @update="updateProperty" />
      
      <!-- Line Properties -->
      <LineProperties v-if="element.type === 'line'" :element="element" @update="updateProperty" />
      
      <!-- Row Properties -->
      <RowProperties v-if="element.type === 'row'" :element="element" :styles="styles" @update="updateProperty" />
      
      <!-- Row Grid Properties -->
      <RowGridProperties v-if="element.type === 'rowgrid'" :element="element" :styles="styles" @update="updateProperty" />
      
      <!-- Spacer Properties -->
      <SpacerProperties v-if="element.type === 'spacer'" :element="element" @update="updateProperty" />
      
      <!-- Page Break Properties -->
      <PageBreakProperties v-if="element.type === 'pageBreak'" :element="element" @update="updateProperty" />
      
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

.no-selection {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 200px;
  color: #999;
  font-size: 13px;
}
</style>
