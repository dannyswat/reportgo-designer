<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue'
import type { StaticRegion, TemplateElement } from '../types'

const props = defineProps<{
  region: StaticRegion | undefined
  label: string
}>()

const emit = defineEmits<{
  'update:region': [region: StaticRegion | undefined]
  close: []
}>()

const scale = 2.5
const pageWidthMm = 210
const minElementWidth = 12
const minElementHeight = 4

const selectedElementId = ref<string | null>(null)
const interaction = ref<{
  mode: 'move' | 'resize-horizontal' | 'resize-vertical'
  startX: number
  startY: number
  element: TemplateElement
} | null>(null)

const regionValue = computed<StaticRegion>(() => props.region ?? { enabled: false, height: 15, elements: [] })

const enabled = computed({
  get: () => props.region?.enabled ?? false,
  set: (value: boolean) => {
    emit('update:region', {
      ...regionValue.value,
      enabled: value
    })
  }
})

const regionHeight = computed({
  get: () => regionValue.value.height,
  set: (value: number) => {
    emit('update:region', {
      ...regionValue.value,
      height: Math.max(5, value)
    })
  }
})

const pageWidthPx = computed(() => pageWidthMm * scale)
const regionHeightPx = computed(() => Math.max(regionHeight.value * scale, 140))

const selectedElementIndex = computed(() => {
  if (!selectedElementId.value) return -1
  return regionValue.value.elements.findIndex((element) => element.id === selectedElementId.value)
})

const selectedElement = computed(() => {
  if (selectedElementIndex.value === -1) return null
  return regionValue.value.elements[selectedElementIndex.value] ?? null
})

const updateRegion = (updates: Partial<StaticRegion>) => {
  emit('update:region', {
    ...regionValue.value,
    ...updates
  })
}

const updateSelectedElement = (updates: Partial<TemplateElement>) => {
  if (selectedElementIndex.value === -1) return
  const elements = [...regionValue.value.elements]
  elements[selectedElementIndex.value] = {
    ...elements[selectedElementIndex.value],
    ...updates
  }
  updateRegion({ elements })
}

const updateSelectedProperty = (key: string, value: any) => {
  if (!selectedElement.value) return
  updateSelectedElement({
    properties: {
      ...selectedElement.value.properties,
      [key]: value
    }
  })
}

const addElement = (type: 'text' | 'image' | 'line') => {
  const id = `${props.label.toLowerCase()}_elem_${Date.now()}`
  const element: TemplateElement = {
    id,
    type,
    x: 15,
    y: type === 'line' ? Math.max(4, regionHeight.value / 2) : 4,
    width: type === 'line' ? 180 : 60,
    height: type === 'line' ? 0 : 10,
    properties: type === 'text'
      ? { content: `${props.label} text`, style: '', align: 'L', condition: '' }
      : type === 'image'
        ? { path: '', align: 'L', condition: '' }
        : { color: '#000000', thickness: 0.5, condition: '' }
  }

  updateRegion({
    enabled: true,
    elements: [...regionValue.value.elements, element]
  })
  selectedElementId.value = id
}

const deleteSelectedElement = () => {
  if (selectedElementIndex.value === -1) return
  updateRegion({
    elements: regionValue.value.elements.filter((_, index) => index !== selectedElementIndex.value)
  })
  selectedElementId.value = null
}

const clamp = (value: number, min: number, max: number) => Math.min(Math.max(value, min), max)

const getRenderedHeight = (element: TemplateElement) => {
  if (element.type === 'line') {
    return Math.max(element.properties.thickness || 0.5, 0.5)
  }
  return Math.max(element.height || 0, minElementHeight)
}

const startInteraction = (event: MouseEvent, element: TemplateElement, mode: 'move' | 'resize-horizontal' | 'resize-vertical') => {
  event.preventDefault()
  event.stopPropagation()
  selectedElementId.value = element.id
  interaction.value = {
    mode,
    startX: event.clientX,
    startY: event.clientY,
    element: {
      ...element,
      properties: { ...element.properties }
    }
  }
  document.addEventListener('mousemove', handlePointerMove)
  document.addEventListener('mouseup', stopInteraction)
}

const handlePointerMove = (event: MouseEvent) => {
  if (!interaction.value) return

  const original = interaction.value.element
  const deltaX = (event.clientX - interaction.value.startX) / scale
  const deltaY = (event.clientY - interaction.value.startY) / scale

  if (interaction.value.mode === 'move') {
    const width = original.type === 'line' ? original.width : Math.max(original.width, minElementWidth)
    const height = getRenderedHeight(original)
    updateSelectedElement({
      x: clamp(original.x + deltaX, 0, pageWidthMm - width),
      y: clamp(original.y + deltaY, 0, regionHeight.value - height)
    })
    return
  }

  if (interaction.value.mode === 'resize-horizontal' || original.type === 'line') {
    updateSelectedElement({
      width: clamp(original.width + deltaX, minElementWidth, pageWidthMm - original.x)
    })
    return
  }

  updateSelectedElement({
    height: clamp(original.height + deltaY, minElementHeight, regionHeight.value - original.y)
  })
}

const stopInteraction = () => {
  interaction.value = null
  document.removeEventListener('mousemove', handlePointerMove)
  document.removeEventListener('mouseup', stopInteraction)
}

onUnmounted(() => {
  stopInteraction()
})

const getElementStyle = (element: TemplateElement) => {
  const baseStyle: Record<string, any> = {
    left: `${element.x * scale}px`,
    top: `${element.y * scale}px`,
    width: `${Math.max(element.width, minElementWidth) * scale}px`,
    height: `${getRenderedHeight(element) * scale}px`
  }

  if (element.type === 'text') {
    baseStyle.color = '#1f2937'
    baseStyle.background = 'rgba(219, 234, 254, 0.75)'
    baseStyle.border = '1px dashed #60a5fa'
    baseStyle.textAlign = element.properties.align === 'C' ? 'center' : element.properties.align === 'R' ? 'right' : 'left'
    return baseStyle
  }

  if (element.type === 'image') {
    baseStyle.background = element.properties.path
      ? `center / contain no-repeat url(${element.properties.path})`
      : 'rgba(220, 252, 231, 0.85)'
    baseStyle.border = '1px dashed #4ade80'
    return baseStyle
  }

  baseStyle.height = `${Math.max((element.properties.thickness || 0.5) * scale, 2)}px`
  baseStyle.background = element.properties.color || '#111827'
  return baseStyle
}

const getElementLabel = (element: TemplateElement) => {
  if (element.type === 'text') return element.properties.content || 'Text'
  if (element.type === 'image') return element.properties.path || 'Image'
  return 'Line'
}
</script>

<template>
  <div class="region-editor">
    <div class="header">
      <h2>{{ label }} Editor</h2>
      <button @click="emit('close')" class="close-btn">✕</button>
    </div>

    <div class="region-toolbar">
      <label class="toggle">
        <input v-model="enabled" type="checkbox" />
        <span>Enable {{ label.toLowerCase() }}</span>
      </label>

      <div class="height-control">
        <label>Height (mm)</label>
        <input v-model.number="regionHeight" type="number" min="5" max="80" step="1" />
      </div>

      <div class="toolbar-actions">
        <button :disabled="!enabled" @click="addElement('text')">+ Text</button>
        <button :disabled="!enabled" @click="addElement('image')">+ Image</button>
        <button :disabled="!enabled" @click="addElement('line')">+ Line</button>
      </div>
    </div>

    <div class="content">
      <div class="canvas-panel">
        <div v-if="enabled" class="canvas-shell">
          <div class="canvas-caption">Drag elements directly in the {{ label.toLowerCase() }} preview. Use the side or bottom handles to resize horizontally or vertically.</div>
          <div class="region-canvas" :style="{ width: `${pageWidthPx}px`, height: `${regionHeightPx}px` }" @click="selectedElementId = null">
            <div class="page-guide">{{ label }} region</div>

            <div
              v-for="element in regionValue.elements"
              :key="element.id"
              class="canvas-element"
              :class="[
                `canvas-element-${element.type}`,
                { selected: selectedElement?.id === element.id }
              ]"
              :style="getElementStyle(element)"
              @click.stop="selectedElementId = element.id"
              @mousedown="startInteraction($event, element, 'move')"
            >
              <template v-if="element.type === 'text'">
                <span class="element-content">{{ getElementLabel(element) }}</span>
              </template>
              <template v-else-if="element.type === 'image' && !element.properties.path">
                <span class="element-content">🖼️ Image</span>
              </template>

              <div v-if="selectedElement?.id === element.id" class="selection-frame">
                <div class="resize-handle resize-handle-e" @mousedown="startInteraction($event, element, 'resize-horizontal')"></div>
                <div v-if="element.type !== 'line'" class="resize-handle resize-handle-s" @mousedown="startInteraction($event, element, 'resize-vertical')"></div>
              </div>
            </div>
          </div>
        </div>

        <div v-else class="empty-state">
          <p>{{ label }} preview is disabled.</p>
          <button @click="enabled = true">Enable {{ label }}</button>
        </div>
      </div>

      <div class="inspector">
        <template v-if="selectedElement">
          <div class="inspector-header">
            <h3>{{ selectedElement.type }} Properties</h3>
            <button class="delete-button" @click="deleteSelectedElement">Delete</button>
          </div>

          <div class="form-row">
            <div class="form-group">
              <label>X</label>
              <input :value="selectedElement.x" type="number" step="0.5" @input="updateSelectedElement({ x: parseFloat(($event.target as HTMLInputElement).value) || 0 })" />
            </div>
            <div class="form-group">
              <label>Y</label>
              <input :value="selectedElement.y" type="number" step="0.5" @input="updateSelectedElement({ y: parseFloat(($event.target as HTMLInputElement).value) || 0 })" />
            </div>
          </div>

          <div v-if="selectedElement.type !== 'line'" class="form-row">
            <div class="form-group">
              <label>Width</label>
              <input :value="selectedElement.width" type="number" step="0.5" @input="updateSelectedElement({ width: parseFloat(($event.target as HTMLInputElement).value) || 0 })" />
            </div>
            <div class="form-group">
              <label>Height</label>
              <input :value="selectedElement.height" type="number" step="0.5" @input="updateSelectedElement({ height: parseFloat(($event.target as HTMLInputElement).value) || 0 })" />
            </div>
          </div>

          <template v-if="selectedElement.type === 'text'">
            <div class="form-group">
              <label>Content</label>
              <input :value="selectedElement.properties.content || ''" type="text" @input="updateSelectedProperty('content', ($event.target as HTMLInputElement).value)" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label>Style</label>
                <input :value="selectedElement.properties.style || ''" type="text" @input="updateSelectedProperty('style', ($event.target as HTMLInputElement).value)" />
              </div>
              <div class="form-group">
                <label>Align</label>
                <select :value="selectedElement.properties.align || 'L'" @change="updateSelectedProperty('align', ($event.target as HTMLSelectElement).value)">
                  <option value="L">Left</option>
                  <option value="C">Center</option>
                  <option value="R">Right</option>
                </select>
              </div>
            </div>
          </template>

          <template v-else-if="selectedElement.type === 'image'">
            <div class="form-group">
              <label>Path</label>
              <input :value="selectedElement.properties.path || ''" type="text" @input="updateSelectedProperty('path', ($event.target as HTMLInputElement).value)" />
            </div>
            <div class="form-group">
              <label>Align</label>
              <select :value="selectedElement.properties.align || 'L'" @change="updateSelectedProperty('align', ($event.target as HTMLSelectElement).value)">
                <option value="L">Left</option>
                <option value="C">Center</option>
                <option value="R">Right</option>
              </select>
            </div>
          </template>

          <template v-else>
            <div class="form-row">
              <div class="form-group">
                <label>Color</label>
                <input :value="selectedElement.properties.color || '#000000'" type="color" @input="updateSelectedProperty('color', ($event.target as HTMLInputElement).value)" />
              </div>
              <div class="form-group">
                <label>Thickness</label>
                <input :value="selectedElement.properties.thickness || 0.5" type="number" min="0.1" step="0.1" @input="updateSelectedProperty('thickness', parseFloat(($event.target as HTMLInputElement).value) || 0.5)" />
              </div>
            </div>
            <div class="form-group">
              <label>Width</label>
              <input :value="selectedElement.width" type="number" step="0.5" @input="updateSelectedElement({ width: parseFloat(($event.target as HTMLInputElement).value) || 0 })" />
            </div>
          </template>

          <div class="form-group">
            <label>Condition</label>
            <input :value="selectedElement.properties.condition || ''" type="text" @input="updateSelectedProperty('condition', ($event.target as HTMLInputElement).value)" />
          </div>
        </template>

        <div v-else class="inspector-empty">
          <p>Select an element in the preview to edit it.</p>
          <p>Add text, image, or line elements from the toolbar above.</p>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.region-editor {
  width: 1120px;
  max-width: calc(100vw - 64px);
  max-height: 88vh;
  background: white;
  border-radius: 12px;
  box-shadow: 0 20px 60px rgba(15, 23, 42, 0.18);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  border-bottom: 1px solid #e5e7eb;
}

.header h2 {
  margin: 0;
  font-size: 18px;
}

.close-btn {
  width: 34px;
  height: 34px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: #6b7280;
  font-size: 22px;
  cursor: pointer;
}

.close-btn:hover {
  background: #f3f4f6;
}

.region-toolbar {
  display: flex;
  align-items: center;
  gap: 18px;
  padding: 14px 20px;
  border-bottom: 1px solid #e5e7eb;
  background: #f8fafc;
}

.toggle {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  color: #334155;
}

.height-control {
  display: flex;
  align-items: center;
  gap: 8px;
}

.height-control label {
  font-size: 13px;
  color: #475569;
}

.height-control input {
  width: 80px;
}

.toolbar-actions {
  display: flex;
  gap: 8px;
  margin-left: auto;
}

.toolbar-actions button,
.empty-state button,
.delete-button {
  padding: 8px 12px;
  border: 1px solid #cbd5e1;
  border-radius: 8px;
  background: white;
  color: #0f172a;
  cursor: pointer;
  font-size: 13px;
}

.toolbar-actions button:hover,
.empty-state button:hover,
.delete-button:hover {
  background: #f8fafc;
}

.toolbar-actions button:disabled {
  opacity: 0.45;
  cursor: default;
}

.content {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 320px;
  min-height: 0;
  flex: 1;
}

.canvas-panel {
  padding: 20px;
  background: #f1f5f9;
  overflow: auto;
}

.canvas-shell {
  min-width: fit-content;
}

.canvas-caption {
  margin-bottom: 12px;
  font-size: 13px;
  color: #475569;
}

.region-canvas {
  position: relative;
  border: 1px solid #cbd5e1;
  border-radius: 12px;
  background:
    linear-gradient(to right, rgba(148, 163, 184, 0.18) 1px, transparent 1px),
    linear-gradient(to bottom, rgba(148, 163, 184, 0.18) 1px, transparent 1px),
    #ffffff;
  background-size: 25px 25px;
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.8), 0 12px 30px rgba(15, 23, 42, 0.08);
}

.page-guide {
  position: absolute;
  top: 10px;
  right: 12px;
  padding: 4px 8px;
  border-radius: 999px;
  background: rgba(15, 23, 42, 0.06);
  color: #475569;
  font-size: 11px;
  pointer-events: none;
}

.canvas-element {
  position: absolute;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 4px 6px;
  color: #0f172a;
  font-size: 12px;
  cursor: move;
  user-select: none;
}

.canvas-element.selected {
  outline: 2px solid #2563eb;
  outline-offset: 1px;
  z-index: 2;
}

.canvas-element-line {
  padding: 0;
}

.element-content {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.selection-frame {
  position: absolute;
  inset: 0;
  pointer-events: none;
}

.resize-handle {
  position: absolute;
  width: 10px;
  height: 10px;
  border: 1px solid white;
  border-radius: 2px;
  background: #2563eb;
  pointer-events: auto;
}

.resize-handle-e {
  top: 50%;
  right: -5px;
  transform: translateY(-50%);
  cursor: ew-resize;
}

.resize-handle-s {
  left: 50%;
  bottom: -5px;
  transform: translateX(-50%);
  cursor: ns-resize;
}

.inspector {
  padding: 20px;
  border-left: 1px solid #e5e7eb;
  background: white;
  overflow: auto;
}

.inspector-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 14px;
}

.inspector-header h3 {
  margin: 0;
  font-size: 15px;
  text-transform: capitalize;
}

.delete-button {
  color: #b91c1c;
}

.form-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.form-group {
  margin-bottom: 12px;
}

.form-group label {
  display: block;
  margin-bottom: 4px;
  font-size: 12px;
  font-weight: 600;
  color: #475569;
}

.form-group input,
.form-group select {
  width: 100%;
  padding: 8px 10px;
  border: 1px solid #cbd5e1;
  border-radius: 8px;
  font-size: 13px;
}

.empty-state,
.inspector-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  min-height: 240px;
  color: #64748b;
  text-align: center;
  padding: 24px;
  border: 1px dashed #cbd5e1;
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.7);
}
</style>
