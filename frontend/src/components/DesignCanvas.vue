<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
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
const contextMenu = ref<{ show: boolean; x: number; y: number; element: TemplateElement | null }>({ show: false, x: 0, y: 0, element: null })

// A4 dimensions in mm, scaled for display
const basePageWidth = 210 * 2.5  // ~525px
const basePageHeight = 297 * 2.5 // ~742px

// Margins from template (in mm, convert to display units)
const margins = computed(() => {
  const m = props.template?.margins || { top: 15, right: 15, bottom: 15, left: 15 }
  const scale = zoom.value / 100
  return {
    top: m.top * 2.5 * scale,
    right: m.right * 2.5 * scale,
    bottom: m.bottom * 2.5 * scale,
    left: m.left * 2.5 * scale
  }
})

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
  contextMenu.value.show = false
}

const handleContextMenu = (event: MouseEvent, element: TemplateElement) => {
  event.preventDefault()
  event.stopPropagation()
  contextMenu.value = {
    show: true,
    x: event.clientX,
    y: event.clientY,
    element
  }
}

const moveToFirst = () => {
  if (!contextMenu.value.element || !props.template) return
  const elementList = props.template.sections[0].elements
  const index = elementList.findIndex((e: TemplateElement) => e.id === contextMenu.value.element!.id)
  if (index > 0) {
    const [element] = elementList.splice(index, 1)
    elementList.unshift(element)
  }
  contextMenu.value.show = false
}

const moveUp = () => {
  if (!contextMenu.value.element || !props.template) return
  const elementList = props.template.sections[0].elements
  const index = elementList.findIndex((e: TemplateElement) => e.id === contextMenu.value.element!.id)
  if (index > 0) {
    [elementList[index - 1], elementList[index]] = [elementList[index], elementList[index - 1]]
  }
  contextMenu.value.show = false
}

const moveDown = () => {
  if (!contextMenu.value.element || !props.template) return
  const elementList = props.template.sections[0].elements
  const index = elementList.findIndex((e: TemplateElement) => e.id === contextMenu.value.element!.id)
  if (index < elementList.length - 1) {
    [elementList[index], elementList[index + 1]] = [elementList[index + 1], elementList[index]]
  }
  contextMenu.value.show = false
}

const moveToLast = () => {
  if (!contextMenu.value.element || !props.template) return
  const elementList = props.template.sections[0].elements
  const index = elementList.findIndex((e: TemplateElement) => e.id === contextMenu.value.element!.id)
  if (index < elementList.length - 1) {
    const [element] = elementList.splice(index, 1)
    elementList.push(element)
  }
  contextMenu.value.show = false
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
  
  // Calculate auto-positioning (in mm)
  let x = element.x
  let y = element.y
  
  if (element.x === -1 || element.y === -1) {
    const elementList = elements.value
    const currentIndex = elementList.findIndex((e: TemplateElement) => e.id === element.id)
    
    // Start position from margin (in mm)
    const topMarginMm = props.template?.margins?.top || 15
    const leftMarginMm = props.template?.margins?.left || 15
    let autoY = topMarginMm
    let autoX = leftMarginMm
    
    // Calculate cumulative height of previous elements (in mm)
    for (let i = 0; i < currentIndex; i++) {
      const prevElement = elementList[i]
      if (prevElement.y !== -1) continue // Skip fixed position elements
      
      // Use actual height or auto-height default (in mm)
      const prevHeight = prevElement.height === -1 ? 20 : prevElement.height
      autoY += prevHeight + (prevElement.properties.spacingAfter || 0)
    }
    
    if (element.x === -1) x = autoX
    if (element.y === -1) y = autoY
  }
  
  // Calculate dimensions with auto-sizing support
  let width = element.width
  let height = element.height
  
  // Auto-width: use full available width minus margins
  if (element.width === -1) {
    const pageWidthMm = basePageWidth / 2.5
    const marginLeftMm = (props.template?.margins?.left || 15)
    const marginRightMm = (props.template?.margins?.right || 15)
    width = pageWidthMm - marginLeftMm - marginRightMm
  }
  
  // Auto-height: use content-based height (minimum for visibility)
  if (element.height === -1) {
    height = element.type === 'line' ? 1 : 20
  }
  
  const baseStyle: Record<string, any> = {
    left: `${x * 2.5 * scale}px`,
    top: `${y * 2.5 * scale}px`,
    width: `${width * 2.5 * scale}px`,
    height: element.type === 'line' ? `${(element.properties.thickness || 1) * 2.5 * scale}px` : `${height * 2.5 * scale}px`,
  }
  
  // Apply element-specific properties
  switch (element.type) {
    case 'text':
    case 'list':
    case 'keyValueList':
      // Apply style properties for text-based elements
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
        // Apply default text properties if no style
        baseStyle.fontSize = element.properties.fontSize ? `${element.properties.fontSize * scale}pt` : `${12 * scale}px`
      }
      
      // Direct align property overrides style alignment
      if (element.properties.align) {
        const align = element.properties.align === 'C' ? 'center' : 
                     element.properties.align === 'R' ? 'right' : 'left'
        baseStyle.textAlign = align
      }
      break
      
    case 'rectangle':
      baseStyle.backgroundColor = element.properties.fillColor || '#ffffff'
      baseStyle.border = `${1 * scale}px solid ${element.properties.borderColor || '#000000'}`
      break
      
    case 'line':
      baseStyle.backgroundColor = element.properties.color || '#000000'
      baseStyle.opacity = (element.properties.opacity || 100) / 100
      
      // Apply line style
      if (element.properties.lineStyle === 'dashed') {
        baseStyle.backgroundImage = `linear-gradient(to right, ${element.properties.color || '#000000'} 50%, transparent 50%)`
        baseStyle.backgroundSize = `${10 * scale}px ${(element.properties.thickness || 1) * scale}px`
        baseStyle.backgroundColor = 'transparent'
      } else if (element.properties.lineStyle === 'dotted') {
        baseStyle.backgroundImage = `linear-gradient(to right, ${element.properties.color || '#000000'} 30%, transparent 30%)`
        baseStyle.backgroundSize = `${5 * scale}px ${(element.properties.thickness || 1) * scale}px`
        baseStyle.backgroundColor = 'transparent'
      }
      break
      
    case 'image':
      if (element.properties.path) {
        baseStyle.backgroundImage = `url(${element.properties.path})`
        baseStyle.backgroundSize = 'contain'
        baseStyle.backgroundRepeat = 'no-repeat'
        baseStyle.backgroundPosition = 'center'
      }
      break
      
    default:
      baseStyle.fontSize = `${12 * scale}px`
  }
  
  return baseStyle
}

// Helper functions for table preview
const getTableHeaderStyle = (element: TemplateElement, column: any) => {
  const scale = zoom.value / 100
  const style: Record<string, any> = {
    textAlign: column.align === 'C' ? 'center' : column.align === 'R' ? 'right' : 'left',
    border: element.properties.border ? '1px solid #333' : 'none',
    padding: `${4 * scale}px ${8 * scale}px`
  }
  
  // Set width - auto width (-1) means flex to fill available space
  if (column.width === -1) {
    style.width = 'auto'
  } else {
    style.width = `${column.width * 2.5 * scale}px`
  }
  
  // Apply header style
  if (element.properties.headerStyle && props.styles) {
    const headerStyle = props.styles.find((s: Style) => s.name === element.properties.headerStyle)
    if (headerStyle) {
      if (headerStyle.fontFamily) style.fontFamily = headerStyle.fontFamily
      if (headerStyle.fontSize) style.fontSize = `${headerStyle.fontSize * scale}px`
      if (headerStyle.fontStyle?.includes('B')) style.fontWeight = 'bold'
      if (headerStyle.fontStyle?.includes('I')) style.fontStyle = 'italic'
      if (headerStyle.textColor) style.color = headerStyle.textColor
      if (headerStyle.fillColor) style.background = headerStyle.fillColor
    }
  }
  
  return style
}

const getTableRowStyle = (element: TemplateElement, rowIndex: number) => {
  const style: Record<string, any> = {}
  
  // Apply alternate row color
  if (element.properties.alternateRowColor && rowIndex % 2 === 0) {
    const color = element.properties.alternateRowColor
    style.background = `rgb(${color.r}, ${color.g}, ${color.b})`
  }
  
  return style
}

const getTableCellStyle = (element: TemplateElement, column: any) => {
  const scale = zoom.value / 100
  const style: Record<string, any> = {
    textAlign: column.align === 'C' ? 'center' : column.align === 'R' ? 'right' : 'left',
    border: element.properties.border ? '1px solid #333' : 'none',
    padding: `${4 * scale}px ${8 * scale}px`
  }
  
  // Set width - auto width (-1) means flex to fill available space
  if (column.width === -1) {
    style.width = 'auto'
  } else {
    style.width = `${column.width * 2.5 * scale}px`
  }
  
  // Apply cell style
  if (element.properties.cellStyle && props.styles) {
    const cellStyle = props.styles.find((s: Style) => s.name === element.properties.cellStyle)
    if (cellStyle) {
      if (cellStyle.fontFamily) style.fontFamily = cellStyle.fontFamily
      if (cellStyle.fontSize) style.fontSize = `${cellStyle.fontSize * scale}px`
      if (cellStyle.fontStyle?.includes('B')) style.fontWeight = 'bold'
      if (cellStyle.fontStyle?.includes('I')) style.fontStyle = 'italic'
      if (cellStyle.textColor) style.color = cellStyle.textColor
    }
  }
  
  return style
}

const getSampleData = (column: any, rowIndex: number) => {
  // Generate sample data based on column format
  if (column.format === 'currency') {
    return `$${(100 + rowIndex * 50).toFixed(2)}`
  } else if (column.format === 'number') {
    return (rowIndex + 1) * 10
  } else if (column.format === 'date') {
    const date = new Date()
    date.setDate(date.getDate() + rowIndex)
    return date.toLocaleDateString()
  } else {
    return `${column.field || 'data'} ${rowIndex + 1}`
  }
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

// Close context menu on click outside
const handleClickOutside = (event: MouseEvent) => {
  const target = event.target as HTMLElement
  if (!target.closest('.context-menu')) {
    contextMenu.value.show = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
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
          @contextmenu="handleContextMenu($event, element)"
        >
          <template v-if="element.type === 'rectangle'">
            <!-- Rectangle shows as a box with fill and border -->
          </template>
          <template v-else-if="element.type === 'line'">
            <!-- Line -->
          </template>
          <template v-else-if="element.type === 'list'">
            <div class="list-preview" :style="{ paddingLeft: `${(element.properties.indent || 10) * (zoom / 100)}px`, width: '100%' }">
              <div class="list-item">
                <span class="bullet">{{ element.properties.bullet || '•' }}</span>
                <span class="list-text">{{ getElementContent(element) }}</span>
              </div>
            </div>
          </template>
          <template v-else-if="element.type === 'keyValueList'">
            <div class="kvlist-preview" style="width: 100%">
              <div class="kv-item" :style="{ gap: `${4 * (zoom / 100)}px` }">
                <span class="key" :style="{ minWidth: `${(element.properties.keyWidth || 40) * (zoom / 100)}px` }">Key:</span>
                <span class="value">Value</span>
              </div>
            </div>
          </template>
          <template v-else-if="element.type === 'table'">
            <div class="table-preview" style="width: 100%">
              <table class="preview-table" :style="{ borderCollapse: element.properties.border ? 'collapse' : 'separate' }">
                <thead v-if="element.properties.columns && element.properties.columns.length">
                  <tr>
                    <th 
                      v-for="(col, idx) in element.properties.columns" 
                      :key="idx"
                      :style="getTableHeaderStyle(element, col)"
                    >
                      {{ col.header || 'Column' }}
                    </th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="rowIdx in 3" :key="rowIdx" :style="getTableRowStyle(element, rowIdx - 1)">
                    <td 
                      v-for="(col, idx) in element.properties.columns" 
                      :key="idx"
                      :style="getTableCellStyle(element, col)"
                    >
                      {{ getSampleData(col, rowIdx - 1) }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </template>
          <template v-else-if="element.type === 'text'">
            <div class="text-content" style="width: 100%">
              {{ getElementContent(element) }}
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
    
    <!-- Context Menu -->
    <div 
      v-if="contextMenu.show" 
      class="context-menu"
      :style="{ left: `${contextMenu.x}px`, top: `${contextMenu.y}px` }"
    >
      <div class="context-menu-item" @click="moveToFirst">
        <span>Move to First</span>
      </div>
      <div class="context-menu-item" @click="moveUp">
        <span>Move Up</span>
      </div>
      <div class="context-menu-item" @click="moveDown">
        <span>Move Down</span>
      </div>
      <div class="context-menu-item" @click="moveToLast">
        <span>Move to Last</span>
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
  align-items: flex-start;
  justify-content: flex-start;
  font-size: 12px;
  color: #333;
  user-select: none;
  transition: all 0.15s ease;
  border: 1px dashed transparent;
  padding: 2px;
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
  border: 1px dashed #99b;
  padding: 4px;
  overflow: hidden;
  word-wrap: break-word;
}

.element-text:not([style*="background"]) {
  background: rgba(200, 220, 255, 0.1);
}

.element-image {
  border: 1px dashed #9b9;
}

.element-image:not([style*="background"]) {
  background: rgba(200, 255, 200, 0.3);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 32px;
}

.element-table {
  border: 1px dashed #b99;
  padding: 4px;
}

.element-table:not([style*="background"]) {
  background: rgba(255, 220, 200, 0.1);
}

.element-line {
  /* Line styles are applied directly from properties */
  cursor: ns-resize;
}

.element-list,
.element-keyValueList {
  border: 1px dashed #bb9;
  padding: 4px;
  overflow: hidden;
}

.element-list:not([style*="background"]),
.element-keyValueList:not([style*="background"]) {
  background: rgba(255, 255, 200, 0.1);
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

.table-preview {
  padding: 2px;
  overflow: auto;
  width: 100%;
}

.preview-table {
  width: 100%;
  font-size: 11px;
  border-spacing: 0;
  table-layout: auto;
}

.preview-table th,
.preview-table td {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 0;
}

.preview-table th {
  font-weight: 600;
  background: #e8e8e8;
}

.preview-table td {
  background: white;
}

.context-menu {
  position: fixed;
  background: white;
  border: 1px solid #ccc;
  border-radius: 4px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
  z-index: 10000;
  min-width: 160px;
  padding: 4px 0;
}

.context-menu-item {
  padding: 8px 16px;
  cursor: pointer;
  font-size: 13px;
  transition: background 0.2s;
}

.context-menu-item:hover {
  background: #f0f0f0;
}

.context-menu-item span {
  display: block;
}
</style>
