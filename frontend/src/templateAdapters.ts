import { main } from '../wailsjs/go/models'
import type { ElementType, TemplateData } from './types'

export function fromBackendTemplate(template: main.TemplateData): TemplateData {
  return toPlainTemplate(template)
}

export function toBackendTemplate(template: TemplateData): main.TemplateData {
  return main.TemplateData.createFrom(template)
}

export function fromElementTypes(types: Array<Record<string, string>>): ElementType[] {
  return types.map((type) => ({
    type: type.type || '',
    label: type.label || type.type || '',
    icon: type.icon || ''
  }))
}

function toPlainTemplate(template: main.TemplateData): TemplateData {
  return JSON.parse(JSON.stringify(template)) as TemplateData
}