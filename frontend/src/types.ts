export interface ElementType {
  type: string
  label: string
  icon: string
}

export interface TemplateElement {
  id: string
  type: string
  x: number
  y: number
  width: number
  height: number
  properties: Record<string, any>
}

export interface TemplateMetadata {
  name: string
  description?: string
  author?: string
  created?: string
  modified?: string
}

export interface TemplateMargins {
  top: number
  right: number
  bottom: number
  left: number
}

export interface TemplateCustomSize {
  width: number
  height: number
}

export interface TemplateDocument {
  orientation: string
  unit: string
  format: string
  margins: TemplateMargins
  customSize?: TemplateCustomSize
}

export interface FontDefinition {
  name?: string
  family: string
  style?: string
  file: string
}

export interface RGBColor {
  r: number
  g: number
  b: number
}

export interface TableColumn {
  header: string
  field: string
  width: number
  align: string
  format: string
}

export interface KeyValueItem {
  key: string
  value: string
}

export interface Style {
  name: string
  extends?: string
  fontFamily?: string
  fontSize?: number
  fontStyle?: string // '', 'B', 'I', 'BI'
  textColor?: string // hex color
  fillColor?: string // hex color
  align?: string // 'L', 'C', 'R'
  lineHeight?: number
}

export interface StaticRegion {
  enabled: boolean
  height: number
  elements: TemplateElement[]
}

export interface Section {
  id: string
  name: string
  pageBreakBefore?: boolean
  pageBreakAfter?: boolean
  condition?: string
  loop?: string
  loopVariable?: string
  paddingLeft?: number
  elements: TemplateElement[]
}

export interface TemplateData {
  version: string
  metadata: TemplateMetadata
  document: TemplateDocument
  fonts?: FontDefinition[]
  styles: Style[]
  header?: StaticRegion
  footer?: StaticRegion
  sections: Section[]
}
