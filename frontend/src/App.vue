<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import Toolbar from './components/Toolbar.vue'
import ElementToolbox from './components/ElementToolbox.vue'
import DesignCanvas from './components/DesignCanvas.vue'
import PropertyPanel from './components/PropertyPanel.vue'
import StyleManager from './components/StyleManager.vue'
import MetadataEditor from './components/MetadataEditor.vue'
import PageSettingsEditor from './components/PageSettingsEditor.vue'
import FontManager from './components/FontManager.vue'
import HeaderFooterEditor from './components/HeaderFooterEditor.vue'
import SectionEditor from './components/SectionEditor.vue'
import SectionNav from './components/SectionNav.vue'
import { NewTemplate, GetElementTypes } from '../wailsjs/go/main/Designer'
import { fromBackendTemplate, fromElementTypes } from './templateAdapters'
import type { ElementType, FontDefinition, Style, StaticRegion, TemplateData, TemplateDocument, TemplateElement, TemplateMetadata, Section } from './types'

interface RowGridChildSelection {
  kind: 'rowgrid-child'
  rowgridId: string
  colIndex: number
  childIndex: number
}

const template = ref<TemplateData | null>(null)
const selectedElement = ref<TemplateElement | null>(null)
const nestedSelection = ref<RowGridChildSelection | null>(null)
const elementTypes = ref<ElementType[]>([])
const currentFilename = ref('')
const activeSectionIndex = ref(0)

// Modal states
const showStyleManager = ref(false)
const showMetadataEditor = ref(false)
const showPageSettings = ref(false)
const showFontManager = ref(false)
const showHeaderEditor = ref(false)
const showFooterEditor = ref(false)
const showSectionEditor = ref(false)
const editingSectionIndex = ref(0)

const activeSection = computed(() => {
  if (!template.value) return null
  return template.value.sections[activeSectionIndex.value] ?? template.value.sections[0] ?? null
})

const fontFamilies = computed(() => {
  if (!template.value) return []
  return [...new Set((template.value.fonts || []).map(f => f.family).filter(Boolean))]
})

onMounted(async () => {
  template.value = fromBackendTemplate(await NewTemplate())
  elementTypes.value = fromElementTypes(await GetElementTypes())
})

const handleNewTemplate = async () => {
  template.value = fromBackendTemplate(await NewTemplate())
  selectedElement.value = null
  nestedSelection.value = null
  currentFilename.value = ''
  activeSectionIndex.value = 0
}

const handleOpenTemplate = (openedTemplate: TemplateData) => {
  template.value = openedTemplate
  selectedElement.value = null
  nestedSelection.value = null
  activeSectionIndex.value = 0
}

const handleUpdateFilename = (filename: string) => {
  currentFilename.value = filename
}

const createElement = (type: string, options?: { x?: number; y?: number; nested?: boolean }): TemplateElement => {
  const nested = options?.nested ?? false
  const defaultAuto = nested || type === 'spacer' || type === 'pageBreak' || type === 'row' || type === 'rowgrid'

  return {
    id: `elem_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
    type,
    x: options?.x !== undefined ? options.x : defaultAuto ? -1 : 50,
    y: options?.y !== undefined ? options.y : defaultAuto ? -1 : 50,
    width: type === 'line' ? 100 : defaultAuto ? -1 : 80,
    height: type === 'line' ? 1 : type === 'spacer' ? 10 : type === 'pageBreak' ? 5 : defaultAuto ? -1 : 30,
    properties: getDefaultProperties(type)
  }
}

const handleAddElement = (type: string, x?: number, y?: number) => {
  if (!template.value || !activeSection.value) return

  const newElement = createElement(type, { x, y })
  activeSection.value.elements.push(newElement)
  nestedSelection.value = null
  selectedElement.value = newElement
}

const handleAddRowGridElement = (rowgridId: string, colIndex: number, type: string) => {
  if (!activeSection.value) return

  const rowgridIndex = activeSection.value.elements.findIndex((element) => element.id === rowgridId && element.type === 'rowgrid')
  if (rowgridIndex === -1) return

  const rowgrid = activeSection.value.elements[rowgridIndex]
  const currentColumns = Array.isArray(rowgrid.properties.columns) ? [...rowgrid.properties.columns] : []
  const columnCount = Math.max(Number(rowgrid.properties.columnCount) || 0, colIndex + 1, currentColumns.length, 1)
  const normalizedColumns = Array.from({ length: columnCount }, (_, index) => {
    const existing = currentColumns[index] as { elements?: TemplateElement[] } | undefined
    return {
      elements: existing?.elements ? [...existing.elements] : []
    }
  })

  normalizedColumns[colIndex].elements.push(createElement(type, { nested: true }))

  const updatedRowGrid: TemplateElement = {
    ...rowgrid,
    properties: {
      ...rowgrid.properties,
      columnCount,
      columns: normalizedColumns
    }
  }

  activeSection.value.elements[rowgridIndex] = updatedRowGrid
  nestedSelection.value = null
  if (selectedElement.value?.id === rowgridId) {
    selectedElement.value = updatedRowGrid
  }
}

const getDefaultProperties = (type: string): Record<string, any> => {
  switch (type) {
    case 'text':
      return { content: 'New Text', style: '', align: 'L', wrap: false, condition: '', spacingAfter: 0 }
    case 'image':
      return { path: '', align: 'L', condition: '', spacingAfter: 0 }
    case 'table':
      return { dataSource: '', columns: [], headerStyle: '', cellStyle: '', border: true, condition: '', spacingAfter: 0 }
    case 'list':
      return { items: '', bullet: '•', indent: 10, style: '', condition: '', spacingAfter: 0 }
    case 'keyValueList':
      return {
        items: [{ key: 'Label', value: 'Value' }],
        keyWidth: 40,
        valueWidth: 0,
        valueAlign: 'L',
        style: '',
        condition: '',
        spacingAfter: 0
      }
    case 'rectangle':
      return { fillColor: '#ffffff', borderColor: '#000000', borderWidth: 1, radius: 0, condition: '', spacingAfter: 0 }
    case 'line':
      return { color: '#000000', thickness: 1, lineStyle: 'solid', opacity: 100, condition: '', spacingAfter: 0 }
    case 'row':
      return { children: [], condition: '', spacingAfter: 0 }
    case 'rowgrid':
      return { columnCount: 2, columns: [], condition: '', spacingAfter: 0 }
    case 'spacer':
      return { height: 10 }
    case 'pageBreak':
      return { condition: '' }
    default:
      return {}
  }
}

const handleSelectElement = (element: TemplateElement | null) => {
  nestedSelection.value = null
  selectedElement.value = element
}

const handleSelectRowGridChild = (rowgridId: string, colIndex: number, childIndex: number) => {
  if (!activeSection.value) return

  const rowgrid = activeSection.value.elements.find((element) => element.id === rowgridId && element.type === 'rowgrid')
  if (!rowgrid) return

  const columns = Array.isArray(rowgrid.properties.columns)
    ? (rowgrid.properties.columns as Array<{ elements?: TemplateElement[] }>)
    : []
  const child = columns[colIndex]?.elements?.[childIndex] ?? null

  nestedSelection.value = child ? { kind: 'rowgrid-child', rowgridId, colIndex, childIndex } : null
  selectedElement.value = child
}

const handleUpdateElement = (updates: Partial<TemplateElement>) => {
  if (!selectedElement.value || !activeSection.value) return

  if (nestedSelection.value?.kind === 'rowgrid-child') {
    const selection = nestedSelection.value
    const rowgridIndex = activeSection.value.elements.findIndex((element) => element.id === selection.rowgridId && element.type === 'rowgrid')
    if (rowgridIndex === -1) return

    const rowgrid = activeSection.value.elements[rowgridIndex]
    const columns = Array.isArray(rowgrid.properties.columns)
      ? [...(rowgrid.properties.columns as Array<{ elements: TemplateElement[] }>)]
      : []
    const column = columns[selection.colIndex]
    if (!column || !column.elements[selection.childIndex]) return

    const nextElements = [...column.elements]
    nextElements[selection.childIndex] = {
      ...nextElements[selection.childIndex],
      ...updates
    }
    columns[selection.colIndex] = {
      ...column,
      elements: nextElements
    }

    const updatedRowGrid: TemplateElement = {
      ...rowgrid,
      properties: {
        ...rowgrid.properties,
        columns
      }
    }

    activeSection.value.elements[rowgridIndex] = updatedRowGrid
    selectedElement.value = nextElements[selection.childIndex]
    return
  }
  
  const section = activeSection.value
  const index = section.elements.findIndex(e => e.id === selectedElement.value?.id)
  if (index !== -1) {
    section.elements[index] = { ...section.elements[index], ...updates }
    selectedElement.value = section.elements[index]
  }
}

const handleDeleteElement = () => {
  if (!selectedElement.value || !activeSection.value) return

  if (nestedSelection.value?.kind === 'rowgrid-child') {
    const selection = nestedSelection.value
    const rowgridIndex = activeSection.value.elements.findIndex((element) => element.id === selection.rowgridId && element.type === 'rowgrid')
    if (rowgridIndex === -1) return

    const rowgrid = activeSection.value.elements[rowgridIndex]
    const columns = Array.isArray(rowgrid.properties.columns)
      ? [...(rowgrid.properties.columns as Array<{ elements: TemplateElement[] }>)]
      : []
    const column = columns[selection.colIndex]
    if (!column) return

    columns[selection.colIndex] = {
      ...column,
      elements: column.elements.filter((_, index) => index !== selection.childIndex)
    }

    activeSection.value.elements[rowgridIndex] = {
      ...rowgrid,
      properties: {
        ...rowgrid.properties,
        columns
      }
    }

    nestedSelection.value = null
    selectedElement.value = null
    return
  }
  
  const section = activeSection.value
  const index = section.elements.findIndex(e => e.id === selectedElement.value?.id)
  if (index !== -1) {
    section.elements.splice(index, 1)
    selectedElement.value = null
  }
}

// Template-level update handlers
const handleUpdateStyles = (styles: Style[]) => {
  if (!template.value) return
  template.value.styles = styles
}

const handleUpdateMetadata = (metadata: TemplateMetadata) => {
  if (!template.value) return
  template.value.metadata = metadata
}

const handleUpdateDocument = (document: TemplateDocument) => {
  if (!template.value) return
  template.value.document = document
}

const handleUpdateFonts = (fonts: FontDefinition[]) => {
  if (!template.value) return
  template.value.fonts = fonts
}

const handleUpdateHeader = (region: StaticRegion | undefined) => {
  if (!template.value) return
  template.value.header = region
}

const handleUpdateFooter = (region: StaticRegion | undefined) => {
  if (!template.value) return
  template.value.footer = region
}

// Section management
const handleAddSection = () => {
  if (!template.value) return
  const id = `section_${Date.now()}`
  template.value.sections.push({
    id,
    name: `Section ${template.value.sections.length + 1}`,
    elements: []
  })
  activeSectionIndex.value = template.value.sections.length - 1
}

const handleDeleteSection = (index: number) => {
  if (!template.value || template.value.sections.length <= 1) return
  template.value.sections.splice(index, 1)
  nestedSelection.value = null
  selectedElement.value = null
  if (activeSectionIndex.value >= template.value.sections.length) {
    activeSectionIndex.value = template.value.sections.length - 1
  }
}

const handleEditSection = (index: number) => {
  editingSectionIndex.value = index
  showSectionEditor.value = true
}

const handleMoveSection = (fromIndex: number, direction: 'up' | 'down') => {
  if (!template.value) return
  const toIndex = direction === 'up' ? fromIndex - 1 : fromIndex + 1
  if (toIndex < 0 || toIndex >= template.value.sections.length) return
  const sections = template.value.sections
  ;[sections[fromIndex], sections[toIndex]] = [sections[toIndex], sections[fromIndex]]
  if (activeSectionIndex.value === fromIndex) activeSectionIndex.value = toIndex
  else if (activeSectionIndex.value === toIndex) activeSectionIndex.value = fromIndex
}

const handleUpdateSection = (section: Section) => {
  if (!template.value) return
  template.value.sections[editingSectionIndex.value] = section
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
      @open-metadata="showMetadataEditor = true"
      @open-page-settings="showPageSettings = true"
      @open-fonts="showFontManager = true"
      @open-header="showHeaderEditor = true"
      @open-footer="showFooterEditor = true"
    />
    <div class="main-content">
      <div class="left-panel">
        <ElementToolbox 
          :elementTypes="elementTypes"
          @add-element="handleAddElement"
        />
        <SectionNav
          v-if="template"
          :sections="template.sections"
          :activeSectionIndex="activeSectionIndex"
          @update:activeSectionIndex="(i) => { activeSectionIndex = i; selectedElement = null }"
          @add-section="handleAddSection"
          @delete-section="handleDeleteSection"
          @edit-section="handleEditSection"
          @move-section="handleMoveSection"
        />
      </div>
      <DesignCanvas 
        :template="template"
        :selectedElement="selectedElement"
        :styles="template?.styles || []"
        :activeSectionIndex="activeSectionIndex"
        @select-element="handleSelectElement"
          @select-rowgrid-element="handleSelectRowGridChild"
        @update-element="handleUpdateElement"
        @add-element="handleAddElement"
        @add-rowgrid-element="handleAddRowGridElement"
      />
      <PropertyPanel 
        :element="selectedElement"
        :template="template"
        :styles="template?.styles || []"
        :showPositionSize="!nestedSelection"
        @update="handleUpdateElement"
        @delete="handleDeleteElement"
      />
    </div>
    
    <!-- Modals -->
    <div v-if="showStyleManager" class="modal-backdrop" @click="showStyleManager = false">
      <StyleManager 
        v-if="template"
        :styles="template.styles"
        :fontFamilies="fontFamilies"
        @update:styles="handleUpdateStyles"
        @close="showStyleManager = false"
        @click.stop
      />
    </div>

    <div v-if="showMetadataEditor" class="modal-backdrop" @click="showMetadataEditor = false">
      <MetadataEditor
        v-if="template"
        :metadata="template.metadata"
        @update:metadata="handleUpdateMetadata"
        @close="showMetadataEditor = false"
        @click.stop
      />
    </div>

    <div v-if="showPageSettings" class="modal-backdrop" @click="showPageSettings = false">
      <PageSettingsEditor
        v-if="template"
        :document="template.document"
        @update:document="handleUpdateDocument"
        @close="showPageSettings = false"
        @click.stop
      />
    </div>

    <div v-if="showFontManager" class="modal-backdrop" @click="showFontManager = false">
      <FontManager
        v-if="template"
        :fonts="template.fonts || []"
        @update:fonts="handleUpdateFonts"
        @close="showFontManager = false"
        @click.stop
      />
    </div>

    <div v-if="showHeaderEditor" class="modal-backdrop" @click="showHeaderEditor = false">
      <HeaderFooterEditor
        v-if="template"
        label="Header"
        :region="template.header"
        @update:region="handleUpdateHeader"
        @close="showHeaderEditor = false"
        @click.stop
      />
    </div>

    <div v-if="showFooterEditor" class="modal-backdrop" @click="showFooterEditor = false">
      <HeaderFooterEditor
        v-if="template"
        label="Footer"
        :region="template.footer"
        @update:region="handleUpdateFooter"
        @close="showFooterEditor = false"
        @click.stop
      />
    </div>

    <div v-if="showSectionEditor && template" class="modal-backdrop" @click="showSectionEditor = false">
      <SectionEditor
        :section="template.sections[editingSectionIndex]"
        @update:section="handleUpdateSection"
        @close="showSectionEditor = false"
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

.left-panel {
  display: flex;
  flex-direction: column;
  width: 200px;
  min-width: 200px;
  overflow-y: auto;
  border-right: 1px solid #ddd;
  background: #fafafa;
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
