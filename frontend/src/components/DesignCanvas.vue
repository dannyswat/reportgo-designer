<script setup lang="ts">
import { ref, computed } from 'vue'
import type { Style } from '../types'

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
  template: any
  selectedElement: TemplateElement | null
  styles?: Style[]
}>()

const emit = defineEmits<{
  'select-element': [element: TemplateElement | null]
  'update-element': [updates: Partial<TemplateElement>]
  'add-element': [type: string, x: number, y: number]
}>()

const canvasRef = ref<HTMLElement | null>(null)
const isDragging = ref(false)
const isResizing = ref(false)
const dragOffset = ref({ x: 0, y: 0 })
const resizeStartSize = ref({ width: 0, height: 0 })
const resizeStartPos = ref({ x: 0, y: 0 })
const showGrid = ref(true)
const snapToGrid = ref(true)
const gridSize = ref(10) // 10px grid
const zoom = ref(100) // 100% zoom

// A4 dimensions in mm, scaled for display
const basePageWidth = 210 * 2.5  // ~525px
const basePageHeight = 297 * 2.5 // ~742px

const pageWidth = computed(() => basePageWidth * (zoom.value / 100))
const pageHeight = computed(() => basePageHeight * (zoom.value / 100))

const snapValue = (value: number): number => {
  if (!snapToGrid.value) return value
  return Math.round(value / gridSize.value) * gridSize.value
}

const zoomIn = () => {
  zoom.value = Math.min(200, zoom.value + 10)
}

const zoomOut = () => {
  zoom.value = Math.max(50, zoom.value - 10)
}

const resetZoom = () => {
  zoom.value = 100
}

const elements = computed(() => {
  return props.template?.sections?.[0]?.elements || []
})

const handleCanvasClick = (event: MouseEvent) => {
  if (event.target === canvasRef.value) {
    emit('select-element', null)
  }
}

const handleElementClick = (event: MouseEvent, element: TemplateElement) => {
  event.stopPropagation()
  emit('select-element', element)
}

const handleMouseDown = (event: MouseEvent, element: TemplateElement) => {
  // Don't start drag if clicking on resize handle
  if ((event.target as HTMLElement).classList.contains('handle')) {
    return
  }
  
  event.preventDefault()
  event.stopPropagation()
  isDragging.value = true
  emit('select-element', element)
  
  const canvasRect = canvasRef.value!.getBoundingClientRect()
  const scale = zoom.value / 100
  dragOffset.value = {
    x: (event.clientX - canvasRect.left) / scale - element.x,
    y: (event.clientY - canvasRect.top) / scale - element.y
  }
  
  document.addEventListener('mousemove', handleMouseMove)
  document.addEventListener('mouseup', handleMouseUp)
}

const handleMouseMove = (event: MouseEvent) => {
  if (!props.selectedElement || !canvasRef.value) return
  
  const canvasRect = canvasRef.value.getBoundingClientRect()
  const scale = zoom.value / 100
  
  if (isDragging.value) {
    const x = (event.clientX - canvasRect.left) / scale - dragOffset.value.x
    const y = (event.clientY - canvasRect.top) / scale - dragOffset.value.y
    
    const snappedX = snapValue(x)
    const snappedY = snapValue(y)
    
    emit('update-element', {
      x: Math.max(0, Math.min(snappedX, basePageWidth - props.selectedElement.width)),
      y: Math.max(0, Math.min(snappedY, basePageHeight - props.selectedElement.height))
    })
  } else if (isResizing.value) {
    const deltaX = (event.clientX - resizeStartPos.value.x) / scale
    const deltaY = (event.clientY - resizeStartPos.value.y) / scale
    
    const newWidth = Math.max(20, resizeStartSize.value.width + deltaX)
    const newHeight = Math.max(10, resizeStartSize.value.height + deltaY)
    
    const snappedWidth = snapValue(newWidth)
    const snappedHeight = snapValue(newHeight)
    
    emit('update-element', {
      width: Math.min(snappedWidth, basePageWidth - props.selectedElement.x),
      height: Math.min(snappedHeight, basePageHeight - props.selectedElement.y)
    })
  }
}

const handleMouseUp = () => {
  isDragging.value = false
  isResizing.value = false
  document.removeEventListener('mousemove', handleMouseMove)
  document.removeEventListener('mouseup', handleMouseUp)
}

const handleResizeStart = (event: MouseEvent) => {
  event.preventDefault()
  event.stopPropagation()
  
  if (!props.selectedElement) return
  
  isResizing.value = true
  resizeStartSize.value = {
    width: props.selectedElement.width,
    height: props.selectedElement.height
  }
  resizeStartPos.value = {
    x: event.clientX,
    y: event.clientY
  }
  
  document.addEventListener('mousemove', handleMouseMove)
  document.addEventListener('mouseup', handleMouseUp)
}

const handleDrop = (event: DragEvent) => {
  event.preventDefault()
  const type = event.dataTransfer?.getData('elementType')
  if (type && canvasRef.value) {
    const rect = canvasRef.value.getBoundingClientRect()
    const scale = zoom.value / 100
    const x = snapValue((event.clientX - rect.left) / scale)
    const y = snapValue((event.clientY - rect.top) / scale)
    emit('add-element', type, x, y)
  }
}

const handleDragOver = (event: DragEvent) => {
  event.preventDefault()
}

const getElementStyle = (element: TemplateElement) => {
  const scale = zoom.value / 100
  const baseStyle: Record<string, any> = {
    left: `${element.x * scale}px`,
    top: `${element.y * scale}px`,
    width: `${element.width * scale}px`,
    height: element.type === 'line' ? '2px' : `${element.height * scale}px`,
  }
  
  // Apply style properties for text-based elements
  if (['text', 'list', 'keyValueList'].includes(element.type)) {
    const styleName = element.properties.style
    const style = props.styles?.find(s => s.name === styleName)
    
    if (style) {
      baseStyle.fontFamily = style.fontFamily || 'Arial'
      baseStyle.fontSize = `${(style.fontSize || 10) * scale}pt`
      baseStyle.fontWeight = style.fontStyle?.includes('B') ? 'bold' : 'normal'
      baseStyle.fontStyle = style.fontStyle?.includes('I') ? 'italic' : 'normal'
      baseStyle.color = style.textColor || '#000000'
      baseStyle.backgroundColor = style.fillColor || 'transparent'
      const align = style.align === 'C' ? 'center' : style.align === 'R' ? 'right' : 'left'
      baseStyle.textAlign = align
      baseStyle.lineHeight = style.lineHeight || 1.2
    } else {
      baseStyle.fontSize = `${12 * scale}px`
    }
  } else {
    baseStyle.fontSize = `${12 * scale}px`
  }
  
  return baseStyle
}

const getElementContent = (element: TemplateElement): string => {
  switch (element.type) {
    case 'text':
      return element.properties.content || 'Text'
    case 'image':
      return '🖼️ Image'
    case 'table':
      return '📊 Table'
    case 'list':
      return element.properties.items || 'List Item'
    case 'keyValueList':
      return element.properties.dataSource || 'Key-Value List'
    default:
      return element.type
  }
}
</script>

<template>
  <div class="canvas-container">
    <div class="canvas-controls">
      <label>
        <input type="checkbox" v-model="showGrid"> Show Grid
      </label>
      <label>
        <input type="checkbox" v-model="snapToGrid"> Snap to Grid
      </label>
      <label>
        Grid Size: <input type="number" v-model.number="gridSize" min="5" max="50" step="5"> px
      </label>
      <div class="zoom-controls">
        <button @click="zoomOut" title="Zoom Out">−</button>
        <span class="zoom-level">{{ zoom }}%</span>
        <button @click="zoomIn" title="Zoom In">+</button>
        <button @click="resetZoom" title="Reset Zoom">Reset</button>
      </div>
    </div>
    <div class="canvas-scroll">
      <div 
        ref="canvasRef"
        class="canvas"
        :class="{ 'show-grid': showGrid }"
        :style="{ 
          width: `${pageWidth}px`, 
          height: `${pageHeight}px`,
          backgroundSize: showGrid ? `${gridSize * zoom / 100}px ${gridSize * zoom / 100}px` : 'auto'
        }"
        @click="handleCanvasClick"
        @drop="handleDrop"
        @dragover="handleDragOver"
      >
        <!-- Page margins indicator -->
        <div class="margins" :style="{
          top: '37.5px',
          left: '37.5px',
          right: '37.5px',
          bottom: '37.5px'
        }"></div>
        
        <!-- Elements -->
        <div
          v-for="element in elements"
          :key="element.id"
          class="element"
          :class="[
            `element-${element.type}`,
            { selected: selectedElement?.id === element.id }
          ]"
          :style="getElementStyle(element)"
          @click="handleElementClick($event, element)"
          @mousedown="handleMouseDown($event, element)"
        >
          <template v-if="element.type === 'rectangle'">
            <!-- Rectangle shows as a box with fill and border -->
          </template>
          <template v-else-if="element.type === 'line'">
            <!-- Line -->
          </template>
          <template v-else-if="element.type === 'list'">
            <div class="list-preview">
              <div class="list-item">
                <span class="bullet">{{ element.properties.bullet || '•' }}</span>
                <span class="list-text">{{ getElementContent(element) }}</span>
              </div>
            </div>
          </template>
          <template v-else-if="element.type === 'keyValueList'">
            <div class="kvlist-preview">
              <div class="kv-item">
                <span class="key">Key:</span>
                <span class="value">Value</span>
              </div>
            </div>
          </template>
          <template v-else>
            {{ getElementContent(element) }}
          </template>
          
          <!-- Resize handles -->
          <div v-if="selectedElement?.id === element.id && element.type !== 'line'" class="resize-handles">
            <div class="handle handle-se" @mousedown="handleResizeStart"></div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.canvas-container {
  flex: 1;
  background: #e0e0e0;
  overflow: auto;
  display: flex;
  flex-direction: column;
}

.canvas-controls {
  display: flex;
  gap: 16px;
  padding: 8px 16px;
  background: #f5f5f5;
  border-bottom: 1px solid #ddd;
  font-size: 13px;
  align-items: center;
}

.canvas-controls label {
  display: flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
}

.canvas-controls input[type="checkbox"] {
  cursor: pointer;
}

.canvas-controls input[type="number"] {
  width: 60px;
  padding: 2px 6px;
  border: 1px solid #ddd;
  border-radius: 3px;
}

.zoom-controls {
  display: flex;
  gap: 4px;
  align-items: center;
  margin-left: auto;
}

.zoom-controls button {
  padding: 4px 10px;
  border: 1px solid #ddd;
  background: white;
  border-radius: 3px;
  cursor: pointer;
  font-size: 14px;
  font-weight: bold;
}

.zoom-controls button:hover {
  background: #f0f0f0;
}

.zoom-level {
  min-width: 50px;
  text-align: center;
  font-weight: 500;
}

.canvas-scroll {
  flex: 1;
  overflow: auto;
  display: flex;
  justify-content: center;
  align-items: flex-start;
  padding: 20px;
}

.canvas {
  background: white;
  box-shadow: 0 2px 10px rgba(0,0,0,0.15);
  position: relative;
  cursor: default;
}

.canvas.show-grid {
  background-image: 
    linear-gradient(to right, #f0f0f0 1px, transparent 1px),
    linear-gradient(to bottom, #f0f0f0 1px, transparent 1px);
  background-color: white;
}

.margins {
  position: absolute;
  border: 1px dashed #ccc;
  pointer-events: none;
}

.element {
  position: absolute;
  cursor: move;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  color: #333;
  user-select: none;
  transition: all 0.15s ease;
  border: 1px dashed transparent;
}

.element:hover {
  border-color: #888;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
}

.element.selected {
  outline: 2px solid #0066cc;
  outline-offset: 1px;
  box-shadow: 0 0 0 4px rgba(0, 102, 204, 0.1);
  z-index: 100;
}

.element-text {
  background: rgba(200, 220, 255, 0.3);
  border: 1px dashed #99b;
  padding: 4px;
}

.element-text.selected {
  background: rgba(200, 220, 255, 0.5);
}

.element-image {
  background: rgba(200, 255, 200, 0.3);
  border: 1px dashed #9b9;
}

.element-image.selected {
  background: rgba(200, 255, 200, 0.5);
}

.element-table {
  background: rgba(255, 220, 200, 0.3);
  border: 1px dashed #b99;
}

.element-table.selected {
  background: rgba(255, 220, 200, 0.5);
}

.element-rectangle {
  background: rgba(240, 240, 240, 0.8);
  border: 1px solid #999;
}

.element-rectangle.selected {
  background: rgba(240, 240, 240, 1);
}

.element-line {
  background: #333;
  height: 2px !important;
}

.element-line.selected {
  background: #0066cc;
  height: 3px !important;
}

.element-list,
.element-keyValueList {
  background: rgba(255, 255, 200, 0.3);
  border: 1px dashed #bb9;
}

.element-list.selected,
.element-keyValueList.selected {
  background: rgba(255, 255, 200, 0.5);
}

.resize-handles {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  pointer-events: none;
}

.handle {
  position: absolute;
  width: 8px;
  height: 8px;
  background: #0066cc;
  border: 1px solid white;
  pointer-events: auto;
}

.handle-se {
  bottom: -4px;
  right: -4px;
  cursor: se-resize;
}

.list-preview {
  padding: 4px;
  overflow: hidden;
}

.list-item {
  display: flex;
  align-items: flex-start;
  gap: 8px;
}

.bullet {
  flex-shrink: 0;
  min-width: 12px;
}

.list-text {
  flex: 1;
  word-break: break-word;
}

.kvlist-preview {
  padding: 4px;
  overflow: hidden;
}

.kv-item {
  display: flex;
  gap: 8px;
}

.key {
  font-weight: 600;
  flex-shrink: 0;
}

.value {
  flex: 1;
}
</style>
