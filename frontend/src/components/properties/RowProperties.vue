<script setup lang="ts">
import type { TemplateElement, Style } from '../../types'

const props = defineProps<{
  element: TemplateElement
  styles: Style[]
}>()

const emit = defineEmits<{
  update: [key: string, value: any]
}>()

interface RowChild {
  type: 'text' | 'image'
  content?: string
  path?: string
  style?: string
  width?: number
  height?: number
  align?: string
  wrap?: boolean
  condition?: string
  spacingAfter?: number
}

const children = (): RowChild[] => {
  return (props.element.properties.children as RowChild[]) || []
}

const addChild = (type: 'text' | 'image') => {
  const list = [...children()]
  if (type === 'text') {
    list.push({ type: 'text', content: 'Text', style: '', width: 0, align: 'L', wrap: false })
  } else {
    list.push({ type: 'image', path: '', width: 0, height: 0, align: 'L' })
  }
  emit('update', 'children', list)
}

const removeChild = (index: number) => {
  const list = [...children()]
  list.splice(index, 1)
  emit('update', 'children', list)
}

const updateChild = (index: number, key: string, value: any) => {
  const list = children().map((c, i) => i === index ? { ...c, [key]: value } : c)
  emit('update', 'children', list)
}

const moveChild = (index: number, direction: 'up' | 'down') => {
  const list = [...children()]
  const target = direction === 'up' ? index - 1 : index + 1
  if (target < 0 || target >= list.length) return
  ;[list[index], list[target]] = [list[target], list[index]]
  emit('update', 'children', list)
}
</script>

<template>
  <div class="section">
    <h4>Row</h4>
    <div class="property-row">
      <label>Condition</label>
      <input type="text" :value="element.properties.condition || ''" @input="emit('update', 'condition', ($event.target as HTMLInputElement).value)" placeholder="{{.ShowRow}}">
    </div>
    <div class="property-row">
      <label>Spacing After (mm)</label>
      <input type="number" :value="element.properties.spacingAfter || 0" @input="emit('update', 'spacingAfter', Number(($event.target as HTMLInputElement).value))" min="0" step="1">
    </div>

    <div class="children-header">
      <h4>Children</h4>
      <div class="add-buttons">
        <button class="small-btn" @click="addChild('text')" title="Add Text">+ Text</button>
        <button class="small-btn" @click="addChild('image')" title="Add Image">+ Image</button>
      </div>
    </div>
    <div v-if="children().length === 0" class="empty-message">No children. Add text or image elements.</div>
    <div v-for="(child, index) in children()" :key="index" class="child-card">
      <div class="child-header">
        <span class="child-type">{{ child.type === 'text' ? '📝' : '🖼️' }} {{ child.type }}</span>
        <div class="child-actions">
          <button class="icon-btn" @click="moveChild(index, 'up')" :disabled="index === 0" title="Move Up">↑</button>
          <button class="icon-btn" @click="moveChild(index, 'down')" :disabled="index === children().length - 1" title="Move Down">↓</button>
          <button class="icon-btn delete" @click="removeChild(index)" title="Remove">×</button>
        </div>
      </div>
      <template v-if="child.type === 'text'">
        <div class="property-row">
          <label>Content</label>
          <input type="text" :value="child.content || ''" @input="updateChild(index, 'content', ($event.target as HTMLInputElement).value)">
        </div>
        <div class="property-row">
          <label>Style</label>
          <select :value="child.style || ''" @change="updateChild(index, 'style', ($event.target as HTMLSelectElement).value)">
            <option value="">None</option>
            <option v-for="style in styles" :key="style.name" :value="style.name">{{ style.name }}</option>
          </select>
        </div>
        <div class="property-row">
          <label>Width (mm, 0=auto)</label>
          <input type="number" :value="child.width || 0" @input="updateChild(index, 'width', Number(($event.target as HTMLInputElement).value))" min="0" step="1">
        </div>
        <div class="property-row">
          <label>Align</label>
          <select :value="child.align || 'L'" @change="updateChild(index, 'align', ($event.target as HTMLSelectElement).value)">
            <option value="L">Left</option>
            <option value="C">Center</option>
            <option value="R">Right</option>
          </select>
        </div>
      </template>
      <template v-else>
        <div class="property-row">
          <label>Path</label>
          <input type="text" :value="child.path || ''" @input="updateChild(index, 'path', ($event.target as HTMLInputElement).value)" placeholder="{{.LogoPath}}">
        </div>
        <div class="property-row">
          <label>Width (mm, 0=auto)</label>
          <input type="number" :value="child.width || 0" @input="updateChild(index, 'width', Number(($event.target as HTMLInputElement).value))" min="0" step="1">
        </div>
        <div class="property-row">
          <label>Height (mm, 0=auto)</label>
          <input type="number" :value="child.height || 0" @input="updateChild(index, 'height', Number(($event.target as HTMLInputElement).value))" min="0" step="1">
        </div>
        <div class="property-row">
          <label>Align</label>
          <select :value="child.align || 'L'" @change="updateChild(index, 'align', ($event.target as HTMLSelectElement).value)">
            <option value="L">Left</option>
            <option value="C">Center</option>
            <option value="R">Right</option>
          </select>
        </div>
      </template>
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
}

.add-buttons {
  display: flex;
  gap: 4px;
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

.child-card {
  border: 1px solid #ddd;
  border-radius: 4px;
  padding: 8px;
  margin-bottom: 8px;
  background: #fafafa;
}

.child-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.child-type {
  font-size: 12px;
  font-weight: 600;
  text-transform: capitalize;
}

.child-actions {
  display: flex;
  gap: 2px;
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
}

.icon-btn:hover { background: #eee; }
.icon-btn:disabled { opacity: 0.4; cursor: default; }
.icon-btn.delete:hover { background: #fee; color: #c00; }
</style>
