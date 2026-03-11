<script setup lang="ts">
import type { TemplateMetadata } from '../types'

const props = defineProps<{
  metadata: TemplateMetadata
}>()

const emit = defineEmits<{
  'update:metadata': [metadata: TemplateMetadata]
  close: []
}>()

const update = (field: keyof TemplateMetadata, value: string) => {
  emit('update:metadata', { ...props.metadata, [field]: value })
}
</script>

<template>
  <div class="metadata-editor">
    <div class="header">
      <h2>Template Metadata</h2>
      <button @click="emit('close')" class="close-btn">✕</button>
    </div>
    <div class="content">
      <div class="form-group">
        <label>Name</label>
        <input type="text" :value="metadata.name" @input="update('name', ($event.target as HTMLInputElement).value)" />
      </div>
      <div class="form-group">
        <label>Description</label>
        <textarea :value="metadata.description" @input="update('description', ($event.target as HTMLTextAreaElement).value)" rows="3"></textarea>
      </div>
      <div class="form-group">
        <label>Author</label>
        <input type="text" :value="metadata.author" @input="update('author', ($event.target as HTMLInputElement).value)" />
      </div>
      <div class="form-group">
        <label>Created</label>
        <input type="text" :value="metadata.created" @input="update('created', ($event.target as HTMLInputElement).value)" placeholder="e.g. 2025-01-01" />
      </div>
      <div class="form-group">
        <label>Modified</label>
        <input type="text" :value="metadata.modified" @input="update('modified', ($event.target as HTMLInputElement).value)" placeholder="Auto-updated on save" />
      </div>
    </div>
  </div>
</template>

<style scoped>
.metadata-editor {
  width: 500px;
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
.form-group { margin-bottom: 12px; }
.form-group label {
  display: block; font-size: 12px; font-weight: 600;
  color: #555; margin-bottom: 4px;
}
.form-group input, .form-group textarea {
  width: 100%; padding: 8px; border: 1px solid #ccc;
  border-radius: 4px; font-size: 14px;
}
.form-group textarea { resize: vertical; }
</style>
