<script setup lang="ts">
import { ref, onMounted } from 'vue'
import Toolbar from './components/Toolbar.vue'
import ElementToolbox from './components/ElementToolbox.vue'
import DesignCanvas from './components/DesignCanvas.vue'
import PropertyPanel from './components/PropertyPanel.vue'
import StyleManager from './components/StyleManager.vue'
import { NewTemplate, GetElementTypes } from '../wailsjs/go/main/Designer'
import type { Style } from './types'

interface ElementType {
  type: string
  label: string
  icon: string
}

interface TemplateElement {
  id: string
  type: string
  x: number
  y: number
  width: number
  height: number
  properties: Record<string, any>
}

interface TemplateSection {
  id: string
  name: string
  elements: TemplateElement[]
}

interface TemplateData {
  name: string
  description: string
  pageSize: string
  orientation: string
  margins: Record<string, number>
  sections: TemplateSection[]
  styles: Style[]
}

const template = ref<TemplateData | null>(null)
const selectedElement = ref<TemplateElement | null>(null)
const elementTypes = ref<ElementType[]>([])
const currentFilename = ref('')
const showStyleManager = ref(false)

onMounted(async () => {
  template.value = await NewTemplate()
  const types = await GetElementTypes()
  // Cast the response to ElementType array
  elementTypes.value = types as unknown as ElementType[]
})

const handleNewTemplate = async () => {
  template.value = await NewTemplate()
  selectedElement.value = null
  currentFilename.value = ''
}

const handleOpenTemplate = (openedTemplate: TemplateData) => {
  template.value = openedTemplate
  selectedElement.value = null
}

const handleUpdateFilename = (filename: string) => {
  currentFilename.value = filename
}

const handleAddElement = (type: string, x?: number, y?: number) => {
  if (!template.value) return
  
  const newElement: TemplateElement = {
    id: `elem_${Date.now()}`,
    type,
    x: x !== undefined ? x : 50,
    y: y !== undefined ? y : 50,
    width: type === 'line' ? 100 : 80,
    height: type === 'line' ? 1 : 30,
    properties: getDefaultProperties(type)
  }
  
  template.value.sections[0].elements.push(newElement)
  selectedElement.value = newElement
}

const getDefaultProperties = (type: string): Record<string, any> => {
  switch (type) {
    case 'text':
      return { content: 'New Text', style: '', fontSize: 12, align: 'L' }
    case 'image':
      return { path: '', alt: '' }
    case 'table':
      return { dataSource: '', columns: [] }
    case 'list':
      return { items: '', bullet: '•', indent: 10, style: '', spacingAfter: 0 }
    case 'keyValueList':
      return { dataSource: '', keyField: 'key', valueField: 'value', separator: ':', keyWidth: 40, style: '', spacingAfter: 0 }
    case 'rectangle':
      return { fillColor: '#ffffff', borderColor: '#000000' }
    case 'line':
      return { color: '#000000', thickness: 1, lineStyle: 'solid', opacity: 100 }
    default:
      return {}
  }
}

const handleSelectElement = (element: TemplateElement | null) => {
  selectedElement.value = element
}

const handleUpdateElement = (updates: Partial<TemplateElement>) => {
  if (!selectedElement.value || !template.value) return
  
  const section = template.value.sections[0]
  const index = section.elements.findIndex(e => e.id === selectedElement.value?.id)
  if (index !== -1) {
    section.elements[index] = { ...section.elements[index], ...updates }
    selectedElement.value = section.elements[index]
  }
}

const handleDeleteElement = () => {
  if (!selectedElement.value || !template.value) return
  
  const section = template.value.sections[0]
  const index = section.elements.findIndex(e => e.id === selectedElement.value?.id)
  if (index !== -1) {
    section.elements.splice(index, 1)
    selectedElement.value = null
  }
}

const handleUpdateStyles = (styles: Style[]) => {
  if (!template.value) return
  template.value.styles = styles
}

</script>

<template>
  <div class="app">
    <Toolbar 
      :template="template"
      @new="handleNewTemplate"
      @open="handleOpenTemplate"
      @update-filename="handleUpdateFilename"
      @open-styles="showStyleManager = true"
    />
    <div class="main-content">
      <ElementToolbox 
        :elementTypes="elementTypes"
        @add-element="handleAddElement"
      />
      <DesignCanvas 
        :template="template"
        :selectedElement="selectedElement"
        :styles="template?.styles || []"
        @select-element="handleSelectElement"
        @update-element="handleUpdateElement"
        @add-element="handleAddElement"
      />
      <PropertyPanel 
        :element="selectedElement"
        :template="template"
        :styles="template?.styles || []"
        @update="handleUpdateElement"
        @delete="handleDeleteElement"
      />
    </div>
    
    <!-- Style Manager Modal -->
    <div v-if="showStyleManager" class="modal-backdrop" @click="showStyleManager = false">
      <StyleManager 
        v-if="template"
        :styles="template.styles"
        @update:styles="handleUpdateStyles"
        @close="showStyleManager = false"
        @click.stop
      />
    </div>
  </div>
</template>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, sans-serif;
  background: #f5f5f5;
}

.app {
  display: flex;
  flex-direction: column;
  height: 100vh;
}

.main-content {
  display: flex;
  flex: 1;
  overflow: hidden;
}

.modal-backdrop {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 999;
}
</style>
