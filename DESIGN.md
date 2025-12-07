# ReportGo Designer - Design Document

## Overview

ReportGo Designer is a visual WYSIWYG desktop application for designing PDF report templates. It provides an intuitive drag-and-drop interface for creating report templates that can be used with the ReportGo engine.

## Technology Stack

- **Frontend**: Vue 3 + TypeScript + Vite
- **Backend**: Go + Wails v2
- **Desktop Framework**: Wails (cross-platform desktop apps)
- **PDF Generation**: ReportGo Engine

## Current State Analysis

### ✅ Completed Features

- Basic Wails desktop app structure
- Vue 3 + TypeScript frontend with Vite
- Element toolbox with element types (text, image, table, list, keyValueList, rectangle, line)
- Design canvas for visual editing
- Property panel (refactored into separate components by type):
  - PositionSizeProperties
  - TextProperties
  - ImageProperties
  - RectangleProperties
  - TableProperties
- Template data structure (JSON format)
- Basic Go backend with Designer service
- XML export capability (basic)
- Launch configurations for VS Code debugging
- Element selection and basic editing
- Element deletion functionality

### ⚠️ Partially Implemented

- Element positioning (manual input only, no drag-and-drop)
- Template management (New template only, missing Open/Save)
- XML export (basic conversion, missing many properties)

### ❌ Missing Core Features

- Drag and drop from toolbox
- Visual element dragging on canvas
- Resize handles
- File operations (Open/Save/Save As)
- Undo/Redo
- Preview/PDF generation
- Style management UI
- Grid/snap functionality

## Architecture

```
┌─────────────────────────────────────────────────┐
│              Wails Desktop App                  │
├──────────────────┬──────────────────────────────┤
│   Vue Frontend   │      Go Backend              │
│                  │                              │
│  - App.vue       │  - Designer Service          │
│  - Components    │  - Template Management       │
│  - Canvas        │  - XML Export                │
│  - Toolbox       │  - PDF Preview               │
│  - Properties    │  - File I/O                  │
└──────────────────┴──────────────────────────────┘
           │                    │
           └────────┬───────────┘
                    │
           ┌────────▼─────────┐
           │  ReportGo Engine │
           │  (PDF Generator) │
           └──────────────────┘
```

## Component Structure

```
frontend/src/
├── App.vue                          # Main application component
├── components/
│   ├── Toolbar.vue                  # Top toolbar (New, Open, Save, etc.)
│   ├── ElementToolbox.vue           # Left panel - element types
│   ├── DesignCanvas.vue             # Center - visual canvas
│   ├── PropertyPanel.vue            # Right panel - element properties
│   └── properties/                  # Property components by element type
│       ├── PositionSizeProperties.vue
│       ├── TextProperties.vue
│       ├── ImageProperties.vue
│       ├── RectangleProperties.vue
│       ├── TableProperties.vue
│       ├── ListProperties.vue       # TODO
│       ├── KeyValueListProperties.vue # TODO
│       └── LineProperties.vue       # TODO
└── types.ts                         # TypeScript interfaces
```

## Data Model

### TemplateElement
```typescript
interface TemplateElement {
  id: string                    // Unique identifier
  type: string                  // Element type
  x: number                     // X position (mm)
  y: number                     // Y position (mm)
  width: number                 // Width (mm)
  height: number                // Height (mm)
  properties: Record<string, any> // Type-specific properties
}
```

### TemplateData
```typescript
interface TemplateData {
  name: string
  description: string
  pageSize: string              // A4, Letter, etc.
  orientation: string           // portrait, landscape
  margins: Record<string, number>
  sections: TemplateSection[]
  styles: Record<string, any>
}
```

## Recommended Features & Implementation Steps

### Phase 1: Core Designer Functionality 🎯

#### 1. Enhanced Canvas Interactions
- **Drag and drop** elements from toolbox to canvas
- **Click and drag** to reposition elements
- **Resize handles** for selected elements
- **Grid/snap-to-grid** functionality
- **Zoom in/out** controls
- **Ruler guides**
- **Multi-element selection** (Ctrl+Click, drag-select box)

#### 2. File Operations
- File dialog integration (Open/Save/Save As)
- Recent files list
- Auto-save functionality
- Undo/Redo stack
- File change detection (unsaved changes warning)

#### 3. Template Settings Panel
- Page configuration (size, orientation, margins)
- Section management (add/delete/reorder sections)
- Switch between sections in canvas

### Phase 2: Advanced Element Properties 📝

#### 4. Style Management
- Style editor panel
- Create/edit/delete styles
- Apply styles to elements
- Style inheritance
- Preview styles in real-time

#### 5. Extended Element Properties
- **List Properties Component** (currently missing)
- **KeyValueList Properties Component** (currently missing)
- **Line Properties Component** (currently missing)
- Font picker with preview
- Color picker for all color properties
- Alignment tools (align left/center/right/top/middle/bottom)
- Distribution tools (space evenly)

#### 6. Data Binding Interface
- Data source browser/tree
- Drag-and-drop data fields to elements
- Go template syntax helper/autocomplete
- Sample data preview

### Phase 3: Preview & Testing 🔍

#### 7. Live Preview
- Integrate ReportGo engine for PDF generation
- Preview panel (side-by-side or modal)
- Sample data editor
- Refresh preview on changes
- Export preview PDF

#### 8. Template Validation
- XSD schema validation
- Visual error indicators
- Validation panel showing all issues
- Quick fix suggestions

### Phase 4: Productivity Features ⚡

#### 9. Layout Helpers
- Element grouping
- Lock elements to prevent editing
- Layer ordering (bring to front/send to back)
- Copy/paste/duplicate elements
- Keyboard shortcuts

#### 10. Template Library
- Built-in template gallery
- Save templates as reusable components
- Import/export template packs
- Template thumbnails

#### 11. Header/Footer Designer
- Dedicated header/footer editing mode
- Page number variables
- Dynamic content support

### Phase 5: Integration & Export 🚀

#### 12. Enhanced Export
- Full XML export with all properties
- Validate XML against XSD schema
- Export with embedded resources
- Generate sample Go code for usage

#### 13. Asset Management
- Image browser/picker
- Font manager (install custom fonts)
- Resource bundling
- External file references

#### 14. Collaboration Features
- Template comments/notes
- Version history
- Export as shareable package

## Implementation Priority Roadmap

### Sprint 1: Essential UX (Week 1-2)
- [ ] Drag & drop from toolbox to canvas
- [ ] Element dragging on canvas
- [ ] Resize handles
- [ ] File dialogs (Open/Save/Save As)
- [ ] Unsaved changes warning

### Sprint 2: Property Enhancements (Week 3-4)
- [ ] Create List, KeyValueList, Line properties components
- [ ] Font picker component
- [ ] Color picker enhancement
- [ ] Style manager panel
- [ ] Apply styles to elements

### Sprint 3: Preview Integration (Week 5-6)
- [ ] Integrate ReportGo engine
- [ ] Sample data editor
- [ ] PDF preview panel
- [ ] Export XML with validation

### Sprint 4: Polish & Productivity (Week 7-8)
- [ ] Undo/Redo implementation
- [ ] Grid/snap functionality
- [ ] Alignment & distribution tools
- [ ] Keyboard shortcuts
- [ ] Copy/paste/duplicate

### Sprint 5: Advanced Features (Week 9-10)
- [ ] Multi-section support
- [ ] Header/footer designer
- [ ] Data binding UI
- [ ] Template validation

## Quick Wins (Priority Implementation) 🎁

### 1. Add Missing Property Components
**Status**: 🔴 Not Started
**Effort**: Low
**Impact**: High

Create the missing property components:
- `ListProperties.vue` - for list elements (bullet style, items, indent)
- `KeyValueListProperties.vue` - for key-value list elements
- `LineProperties.vue` - for line elements (color, thickness, style)

### 2. File Dialogs
**Status**: 🔴 Not Started
**Effort**: Low
**Impact**: High

Integrate Wails runtime dialogs:
- Open file dialog with .json filter
- Save/Save As dialog
- Wire up to existing Designer methods
- Show current filename in toolbar

### 3. Canvas Visual Feedback
**Status**: 🔴 Not Started
**Effort**: Low
**Impact**: Medium

Enhance visual feedback:
- Highlight border for selected element
- Hover state for elements
- Selection indicator (blue border)
- Visual handles (resize corners)

### 4. Element Deletion
**Status**: ✅ Completed
**Notes**: Already implemented via PropertyPanel delete button

### 5. Basic XML Export Improvement
**Status**: 🟡 In Progress
**Effort**: Medium
**Impact**: High

Complete XML export for all element types:
- Add missing element types (list, keyValueList)
- Include all properties in export
- Add styles section
- Proper XML formatting and escaping

## Technical Considerations

### Wails Integration
- Use `runtime.LogInfo()` for debugging
- File dialogs: `runtime.OpenFileDialog()`, `runtime.SaveFileDialog()`
- Events: Use `runtime.EventsEmit()` and `runtime.EventsOn()`

### State Management
- Currently using Vue `ref` - suitable for current scope
- Consider Pinia if state becomes complex
- Template changes should trigger reactive updates

### Performance
- Canvas rendering: Use virtual DOM efficiently
- Large templates: Consider virtualization
- Preview generation: Debounce PDF generation calls

### Cross-Platform Considerations
- File paths: Use Go `filepath` package
- Native dialogs: Wails provides platform-native dialogs
- Fonts: Platform-specific font availability

## Future Enhancements

### Advanced Features (Post v1.0)
- Conditional formatting rules
- Expression builder for data binding
- Chart/graph elements
- Barcode/QR code elements
- Collaborative editing (cloud sync)
- Template marketplace
- AI-powered template suggestions
- Responsive templates (different layouts for different page sizes)

### Integration Features
- REST API for template management
- CLI for batch operations
- Plugin system for custom elements
- Git integration for version control

## Development Guidelines

### Code Style
- Use TypeScript strict mode
- Follow Vue 3 Composition API patterns
- Component props should be strongly typed
- Use meaningful variable names

### Testing Strategy
- Unit tests for utilities and helpers
- Component tests for Vue components
- Integration tests for Wails bindings
- E2E tests for critical workflows

### Documentation
- JSDoc for complex functions
- Component documentation in storybook
- User guide and tutorials
- API documentation for Go backend

## Resources

- [Wails Documentation](https://wails.io/docs/introduction)
- [Vue 3 Documentation](https://vuejs.org/)
- [ReportGo Engine](../reportgo)
- [ReportGo Schema](../reportgo/schemas/reportgo.xsd)
