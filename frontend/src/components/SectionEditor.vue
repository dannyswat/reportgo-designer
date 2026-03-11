<script setup lang="ts">
import type { Section } from '../types'

const props = defineProps<{
  section: Section
}>()

const emit = defineEmits<{
  'update:section': [section: Section]
  close: []
}>()

const update = (partial: Partial<Section>) => {
  emit('update:section', { ...props.section, ...partial })
}
</script>

<template>
  <div class="section-editor">
    <div class="header">
      <h2>Section Settings</h2>
      <button @click="emit('close')" class="close-btn">✕</button>
    </div>
    <div class="content">
      <div class="form-group">
        <label>Section Name</label>
        <input type="text" :value="section.name" @input="update({ name: ($event.target as HTMLInputElement).value })" />
      </div>

      <h3 class="section-label">Conditional / Loop</h3>
      <div class="form-group">
        <label>Condition</label>
        <input type="text" :value="section.condition" @input="update({ condition: ($event.target as HTMLInputElement).value })" placeholder="e.g. {{.ShowSection}}" />
        <span class="hint">Only render this section when condition is truthy</span>
      </div>
      <div class="form-group">
        <label>Loop</label>
        <input type="text" :value="section.loop" @input="update({ loop: ($event.target as HTMLInputElement).value })" placeholder="e.g. {{.Items}}" />
        <span class="hint">Repeat this section for each item in the collection</span>
      </div>
      <div class="form-group">
        <label>Loop Variable</label>
        <input type="text" :value="section.loopVariable" @input="update({ loopVariable: ($event.target as HTMLInputElement).value })" placeholder="e.g. item" />
        <span class="hint">Variable name for the current loop item (access as .item.Field)</span>
      </div>

      <h3 class="section-label">Layout</h3>
      <div class="form-group">
        <label>Padding Left (mm)</label>
        <input type="number" :value="section.paddingLeft || 0" @input="update({ paddingLeft: parseFloat(($event.target as HTMLInputElement).value) || 0 })" step="1" min="0" />
      </div>
      <div class="form-row">
        <label class="toggle">
          <input type="checkbox" :checked="section.pageBreakBefore" @change="update({ pageBreakBefore: ($event.target as HTMLInputElement).checked })" />
          <span>Page break before</span>
        </label>
        <label class="toggle">
          <input type="checkbox" :checked="section.pageBreakAfter" @change="update({ pageBreakAfter: ($event.target as HTMLInputElement).checked })" />
          <span>Page break after</span>
        </label>
      </div>
    </div>
  </div>
</template>

<style scoped>
.section-editor {
  width: 480px;
  background: white;
  border-radius: 8px;
  box-shadow: 0 4px 24px rgba(0, 0, 0, 0.3);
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
.content { padding: 20px; }
.section-label { font-size: 14px; color: #333; margin: 16px 0 8px; }
.form-group { margin-bottom: 12px; }
.form-group label { display: block; font-size: 12px; font-weight: 600; color: #555; margin-bottom: 4px; }
.form-group input, .form-group select {
  width: 100%; padding: 8px; border: 1px solid #ccc; border-radius: 4px; font-size: 14px;
}
.hint { display: block; font-size: 11px; color: #999; margin-top: 2px; }
.form-row { display: flex; gap: 16px; margin-bottom: 12px; }
.toggle { display: flex; align-items: center; gap: 8px; font-size: 14px; cursor: pointer; }
.toggle input { width: 16px; height: 16px; }
</style>
