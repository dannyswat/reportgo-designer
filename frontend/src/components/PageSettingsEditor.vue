<script setup lang="ts">
import type { TemplateDocument, TemplateMargins, TemplateCustomSize } from '../types'

const props = defineProps<{
  document: TemplateDocument
}>()

const emit = defineEmits<{
  'update:document': [document: TemplateDocument]
  close: []
}>()

const pageFormats = ['A3', 'A4', 'A5', 'Letter', 'Legal', 'Custom']

const update = (partial: Partial<TemplateDocument>) => {
  emit('update:document', { ...props.document, ...partial })
}

const updateMargin = (field: keyof TemplateMargins, value: number) => {
  update({ margins: { ...props.document.margins, [field]: value } })
}

const updateCustomSize = (field: keyof TemplateCustomSize, value: number) => {
  const current = props.document.customSize || { width: 210, height: 297 }
  update({ customSize: { ...current, [field]: value } })
}

const handleFormatChange = (format: string) => {
  if (format === 'Custom') {
    update({ format: 'Custom', customSize: props.document.customSize || { width: 210, height: 297 } })
  } else {
    update({ format, customSize: undefined })
  }
}
</script>

<template>
  <div class="page-settings">
    <div class="header">
      <h2>Page Settings</h2>
      <button @click="emit('close')" class="close-btn">✕</button>
    </div>
    <div class="content">
      <div class="form-row">
        <div class="form-group">
          <label>Page Format</label>
          <select :value="document.format" @change="handleFormatChange(($event.target as HTMLSelectElement).value)">
            <option v-for="f in pageFormats" :key="f" :value="f">{{ f }}</option>
          </select>
        </div>
        <div class="form-group">
          <label>Orientation</label>
          <select :value="document.orientation" @change="update({ orientation: ($event.target as HTMLSelectElement).value })">
            <option value="portrait">Portrait</option>
            <option value="landscape">Landscape</option>
          </select>
        </div>
        <div class="form-group">
          <label>Unit</label>
          <select :value="document.unit" @change="update({ unit: ($event.target as HTMLSelectElement).value })">
            <option value="mm">mm</option>
            <option value="cm">cm</option>
            <option value="in">in</option>
            <option value="pt">pt</option>
          </select>
        </div>
      </div>

      <div v-if="document.format === 'Custom'" class="form-row">
        <div class="form-group">
          <label>Width ({{ document.unit }})</label>
          <input type="number" :value="document.customSize?.width ?? 210" @input="updateCustomSize('width', parseFloat(($event.target as HTMLInputElement).value) || 0)" step="0.1" min="0" />
        </div>
        <div class="form-group">
          <label>Height ({{ document.unit }})</label>
          <input type="number" :value="document.customSize?.height ?? 297" @input="updateCustomSize('height', parseFloat(($event.target as HTMLInputElement).value) || 0)" step="0.1" min="0" />
        </div>
      </div>

      <h3 class="section-label">Margins ({{ document.unit }})</h3>
      <div class="form-row">
        <div class="form-group">
          <label>Top</label>
          <input type="number" :value="document.margins.top" @input="updateMargin('top', parseFloat(($event.target as HTMLInputElement).value) || 0)" step="0.5" min="0" />
        </div>
        <div class="form-group">
          <label>Right</label>
          <input type="number" :value="document.margins.right" @input="updateMargin('right', parseFloat(($event.target as HTMLInputElement).value) || 0)" step="0.5" min="0" />
        </div>
        <div class="form-group">
          <label>Bottom</label>
          <input type="number" :value="document.margins.bottom" @input="updateMargin('bottom', parseFloat(($event.target as HTMLInputElement).value) || 0)" step="0.5" min="0" />
        </div>
        <div class="form-group">
          <label>Left</label>
          <input type="number" :value="document.margins.left" @input="updateMargin('left', parseFloat(($event.target as HTMLInputElement).value) || 0)" step="0.5" min="0" />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.page-settings {
  width: 520px;
  background: white;
  border-radius: 8px;
  box-shadow: 0 4px 24px rgba(0, 0, 0, 0.3);
}
.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  border-bottom: 1px solid #ddd;
}
.header h2 { font-size: 18px; margin: 0; }
.close-btn {
  background: none; border: none; font-size: 24px; cursor: pointer;
  color: #666; width: 32px; height: 32px; display: flex;
  align-items: center; justify-content: center; border-radius: 4px;
}
.close-btn:hover { background: #f0f0f0; }
.content { padding: 20px; }
.section-label { font-size: 14px; color: #333; margin: 16px 0 8px; }
.form-row { display: flex; gap: 12px; margin-bottom: 12px; }
.form-group { flex: 1; }
.form-group label {
  display: block; font-size: 12px; font-weight: 600;
  color: #555; margin-bottom: 4px;
}
.form-group input, .form-group select {
  width: 100%; padding: 8px; border: 1px solid #ccc;
  border-radius: 4px; font-size: 14px;
}
</style>
