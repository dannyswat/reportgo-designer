export interface TemplateElement {
  id: string
  type: string
  x: number
  y: number
  width: number
  height: number
  properties: Record<string, any>
}

export interface PageConfig {
  width: number
  height: number
  marginTop: number
  marginBottom: number
  marginLeft: number
  marginRight: number
}

export interface Template {
  name: string
  page: PageConfig
  styles: Style[]
  sections: Section[]
}

export interface Style {
  name: string
  fontFamily?: string
  fontSize?: number
  fontStyle?: string // '', 'B', 'I', 'BI'
  textColor?: string // hex color
  fillColor?: string // hex color
  align?: string // 'L', 'C', 'R'
  lineHeight?: number
}

export interface Section {
  name: string
  elements: TemplateElement[]
}
