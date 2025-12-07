<script setup lang="ts">
import { ref, computed } from 'vue'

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
}>()

const emit = defineEmits<{
  'select-element': [element: TemplateElement | null]
  'update-element': [updates: Partial<TemplateElement>]
}>()

const canvasRef = ref<HTMLElement | null>(null)
const isDragging = ref(false)
const dragOffset = ref({ x: 0, y: 0 })

// A4 dimensions in mm, scaled for display
const pageWidth = 210 * 2.5  // ~525px
const pageHeight = 297 * 2.5 // ~742px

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
  event.preventDefault()
  isDragging.value = true
  emit('select-element', element)
  
  const rect = (event.target as HTMLElement).getBoundingClientRect()
  dragOffset.value = {
    x: event.clientX - rect.left,
    y: event.clientY - rect.top
  }
  
  document.addEventListener('mousemove', handleMouseMove)
  document.addEventListener('mouseup', handleMouseUp)
}

const handleMouseMove = (event: MouseEvent) => {
  if (!isDragging.value || !props.selectedElement || !canvasRef.value) return
  
  const canvasRect = canvasRef.value.getBoundingClientRect()
  const x = event.clientX - canvasRect.left - dragOffset.value.x
  const y = event.clientY - canvasRect.top - dragOffset.value.y
  
  emit('update-element', {
    x: Math.max(0, Math.min(x, pageWidth - props.selectedElement.width)),
    y: Math.max(0, Math.min(y, pageHeight - props.selectedElement.height))
  })
}

const handleMouseUp = () => {
  isDragging.value = false
  document.removeEventListener('mousemove', handleMouseMove)
  document.removeEventListener('mouseup', handleMouseUp)
}

const handleDrop = (event: DragEvent) => {
  event.preventDefault()
  const type = event.dataTransfer?.getData('elementType')
  if (type && canvasRef.value) {
    const rect = canvasRef.value.getBoundingClientRect()
    const x = event.clientX - rect.left
    const y = event.clientY - rect.top
    // The parent will handle adding the element
  }
}

const handleDragOver = (event: DragEvent) => {
  event.preventDefault()
}

const getElementStyle = (element: TemplateElement) => {
  return {
    left: `${element.x}px`,
    top: `${element.y}px`,
    width: `${element.width}px`,
    height: element.type === 'line' ? '2px' : `${element.height}px`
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
      return '📋 List'
    case 'keyValueList':
      return '✅ Key-Value List'
    default:
      return element.type
  }
}
</script>

<template>
  <div class="canvas-container">
    <div class="canvas-scroll">
      <div 
        ref="canvasRef"
        class="canvas"
        :style="{ width: `${pageWidth}px`, height: `${pageHeight}px` }"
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
            <!-- Rectangle shows as a box -->
          </template>
          <template v-else-if="element.type === 'line'">
            <!-- Line -->
          </template>
          <template v-else>
            {{ getElementContent(element) }}
          </template>
          
          <!-- Resize handles -->
          <div v-if="selectedElement?.id === element.id" class="resize-handles">
            <div class="handle handle-se"></div>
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
  justify-content: center;
  padding: 20px;
}

.canvas-scroll {
  display: flex;
  justify-content: center;
  align-items: flex-start;
}

.canvas {
  background: white;
  box-shadow: 0 2px 10px rgba(0,0,0,0.15);
  position: relative;
  cursor: default;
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
</style>
