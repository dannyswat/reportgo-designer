<script setup lang="ts">
import { ref, computed } from 'vue'
import type { StaticRegion, TemplateElement } from '../types'

const props = defineProps<{
  region: StaticRegion | undefined
  label: string
}>()

const emit = defineEmits<{
  'update:region': [region: StaticRegion | undefined]
  close: []
}>()

const enabled = computed({
  get: () => props.region?.enabled ?? false,
  set: (val: boolean) => {
    if (val) {
      emit('update:region', { enabled: true, height: props.region?.height ?? 15, elements: props.region?.elements ?? [] })
    } else if (props.region) {
      emit('update:region', { ...props.region, enabled: false })
    }
  }
})

const height = computed({
  get: () => props.region?.height ?? 15,
  set: (val: number) => {
    if (props.region) emit('update:region', { ...props.region, height: val })
  }
})

const elements = computed(() => props.region?.elements ?? [])

const selectedElementId = ref<string | null>(null)
const selectedElement = computed(() => elements.value.find(e => e.id === selectedElementId.value) ?? null)

const allowedTypes = ['text', 'image', 'line'] as const

const addElement = (type: string) => {
  if (!props.region) return
  const id = `${props.label.toLowerCase()}_elem_${Date.now()}`
  const newEl: TemplateElement = {
    id,
    type,
    x: 15, y: type === 'line' ? (props.region.height / 2) : 4,
    width: type === 'line' ? 180 : 60,
    height: type === 'line' ? 0 : 10,
    properties: type === 'text'
      ? { content: 'Text', style: '', align: 'L', condition: '' }
      : type === 'image'
        ? { path: '', align: 'L', condition: '' }
        : { color: '#000000', thickness: 0.5, condition: '' }
  }
  emit('update:region', { ...props.region, elements: [...props.region.elements, newEl] })
  selectedElementId.value = id
}

const updateElement = (index: number, updates: Partial<TemplateElement>) => {
  if (!props.region) return
  const newElements = [...props.region.elements]
  newElements[index] = { ...newElements[index], ...updates }
  emit('update:region', { ...props.region, elements: newElements })
}

const updateElementProp = (index: number, key: string, value: any) => {
  if (!props.region) return
  const el = props.region.elements[index]
  updateElement(index, { properties: { ...el.properties, [key]: value } })
}

const deleteElement = (index: number) => {
  if (!props.region) return
  const newElements = props.region.elements.filter((_, i) => i !== index)
  emit('update:region', { ...props.region, elements: newElements })
  selectedElementId.value = null
}
</script>

<template>
  <div class="region-editor">
    <div class="header">
      <h2>{{ label }} Editor</h2>
      <button @click="emit('close')" class="close-btn">✕</button>
    </div>
    <div class="content">
      <div class="region-settings">
        <label class="toggle">
          <input type="checkbox" v-model="enabled" />
          <span>Enable {{ label.toLowerCase() }}</span>
        </label>
        <div v-if="enabled" class="form-group">
          <label>Height (mm)</label>
          <input type="number" v-model.number="height" min="5" max="80" step="1" />
        </div>
      </div>

      <div v-if="enabled" class="elements-section">
        <div class="elements-header">
          <h3>Elements</h3>
          <div class="add-buttons">
            <button v-for="t in allowedTypes" :key="t" @click="addElement(t)" class="btn-add">
              + {{ t }}
            </button>
          </div>
        </div>

        <div class="element-list">
          <div
            v-for="(el, index) in elements"
            :key="el.id"
            class="element-item"
            :class="{ selected: selectedElementId === el.id }"
            @click="selectedElementId = el.id"
          >
            <span class="elem-type">{{ el.type }}</span>
            <span class="elem-summary" v-if="el.type === 'text'">{{ (el.properties?.content || '').substring(0, 30) }}</span>
            <span class="elem-summary" v-else-if="el.type === 'image'">{{ el.properties?.path || '(no path)' }}</span>
            <span class="elem-summary" v-else>line</span>
            <button @click.stop="deleteElement(index)" class="btn-del">✕</button>
          </div>
          <div v-if="elements.length === 0" class="empty-message">No elements. Add text, image, or line.</div>
        </div>

        <div v-if="selectedElement" class="element-editor">
          <h4>{{ selectedElement.type }} properties</h4>
          <template v-for="(el, index) in elements" :key="el.id">
            <div v-if="el.id === selectedElementId" class="props-form">
              <!-- Common positional -->
              <div class="form-row">
                <div class="form-group"><label>X</label><input type="number" :value="el.x" @input="updateElement(index, { x: parseFloat(($event.target as HTMLInputElement).value) || 0 })" step="0.5" /></div>
                <div class="form-group"><label>Y</label><input type="number" :value="el.y" @input="updateElement(index, { y: parseFloat(($event.target as HTMLInputElement).value) || 0 })" step="0.5" /></div>
              </div>
              <div v-if="el.type !== 'line'" class="form-row">
                <div class="form-group"><label>Width</label><input type="number" :value="el.width" @input="updateElement(index, { width: parseFloat(($event.target as HTMLInputElement).value) || 0 })" step="0.5" /></div>
                <div class="form-group"><label>Height</label><input type="number" :value="el.height" @input="updateElement(index, { height: parseFloat(($event.target as HTMLInputElement).value) || 0 })" step="0.5" /></div>
              </div>
              <!-- Text-specific -->
              <template v-if="el.type === 'text'">
                <div class="form-group"><label>Content</label><input type="text" :value="el.properties?.content" @input="updateElementProp(index, 'content', ($event.target as HTMLInputElement).value)" /></div>
                <div class="form-row">
                  <div class="form-group"><label>Style</label><input type="text" :value="el.properties?.style" @input="updateElementProp(index, 'style', ($event.target as HTMLInputElement).value)" placeholder="style name" /></div>
                  <div class="form-group">
                    <label>Align</label>
                    <select :value="el.properties?.align || 'L'" @change="updateElementProp(index, 'align', ($event.target as HTMLSelectElement).value)">
                      <option value="L">Left</option><option value="C">Center</option><option value="R">Right</option>
                    </select>
                  </div>
                </div>
              </template>
              <!-- Image-specific -->
              <template v-if="el.type === 'image'">
                <div class="form-group"><label>Path</label><input type="text" :value="el.properties?.path" @input="updateElementProp(index, 'path', ($event.target as HTMLInputElement).value)" /></div>
                <div class="form-group">
                  <label>Align</label>
                  <select :value="el.properties?.align || 'L'" @change="updateElementProp(index, 'align', ($event.target as HTMLSelectElement).value)">
                    <option value="L">Left</option><option value="C">Center</option><option value="R">Right</option>
                  </select>
                </div>
              </template>
              <!-- Line-specific -->
              <template v-if="el.type === 'line'">
                <div class="form-row">
                  <div class="form-group"><label>Color</label><input type="color" :value="el.properties?.color || '#000000'" @input="updateElementProp(index, 'color', ($event.target as HTMLInputElement).value)" /></div>
                  <div class="form-group"><label>Width</label><input type="number" :value="el.properties?.thickness || 0.5" @input="updateElementProp(index, 'thickness', parseFloat(($event.target as HTMLInputElement).value) || 0.5)" step="0.1" min="0.1" /></div>
                </div>
              </template>
              <!-- Condition (all types) -->
              <div class="form-group"><label>Condition</label><input type="text" :value="el.properties?.condition" @input="updateElementProp(index, 'condition', ($event.target as HTMLInputElement).value)" placeholder="e.g. {{.ShowField}}" /></div>
            </div>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.region-editor {
  width: 600px;
  max-height: 80vh;
  background: white;
  border-radius: 8px;
  box-shadow: 0 4px 24px rgba(0, 0, 0, 0.3);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.header {
  display: flex; justify-content: space-between; align-items: center;
  padding: 16px 20px; border-bottom: 1px solid #ddd;
}
.header h2 { font-size: 18px; margin: 0; }
.close-btn {
  background: none; border: none; font-size: 24px; cursor: pointer;
  color: #666; width: 32px; height: 32px; display: flex;
  align-items: center; justify-content: center; border-radius: 4px;
}
.close-btn:hover { background: #f0f0f0; }
.content { padding: 20px; overflow-y: auto; }
.region-settings { margin-bottom: 16px; }
.toggle { display: flex; align-items: center; gap: 8px; font-size: 14px; cursor: pointer; }
.toggle input { width: 16px; height: 16px; }
.form-group { margin-top: 8px; }
.form-group label { display: block; font-size: 12px; font-weight: 600; color: #555; margin-bottom: 4px; }
.form-group input, .form-group select {
  width: 100%; padding: 6px 8px; border: 1px solid #ccc; border-radius: 4px; font-size: 13px;
}
.form-row { display: flex; gap: 8px; }
.form-row .form-group { flex: 1; }
.elements-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px; }
.elements-header h3 { font-size: 14px; margin: 0; color: #333; }
.add-buttons { display: flex; gap: 4px; }
.btn-add {
  padding: 4px 10px; background: #eee; border: 1px solid #ccc;
  border-radius: 4px; cursor: pointer; font-size: 12px;
}
.btn-add:hover { background: #ddd; }
.element-list { border: 1px solid #ddd; border-radius: 4px; margin-bottom: 12px; }
.element-item {
  display: flex; align-items: center; padding: 8px 10px; gap: 8px;
  border-bottom: 1px solid #eee; cursor: pointer;
}
.element-item:last-child { border-bottom: none; }
.element-item:hover { background: #f8f8f8; }
.element-item.selected { background: #e8f0fe; }
.elem-type { font-weight: 600; font-size: 12px; text-transform: uppercase; color: #0066cc; min-width: 40px; }
.elem-summary { flex: 1; font-size: 13px; color: #666; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.btn-del {
  background: none; border: none; cursor: pointer; color: #999; font-size: 14px;
  padding: 2px 6px; border-radius: 4px;
}
.btn-del:hover { background: #fee; color: #c00; }
.element-editor { border-top: 1px solid #ddd; padding-top: 12px; }
.element-editor h4 { font-size: 13px; margin: 0 0 10px; color: #333; text-transform: capitalize; }
.props-form { display: flex; flex-direction: column; gap: 8px; }
.empty-message { padding: 16px; color: #999; font-size: 13px; text-align: center; }
</style>
