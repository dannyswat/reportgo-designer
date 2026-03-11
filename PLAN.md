# ReportGo Designer Implementation Plan

## Goal

Bring `reportgo-designer` up to feature parity with the current `reportgo` engine, using the real state of both codebases rather than the older design notes.

This plan is based on:

- `reportgo` at `v0.4.0`
- the engine and model code under `reportgo/internal/models`, `reportgo/internal/engine`, and `reportgo/pkg/reportgo`
- the actual implemented designer backend in `reportgo-designer/designer.go`
- the actual implemented frontend in `reportgo-designer/frontend/src`

## What Is Actually Implemented Today

The current designer is more capable than its original design doc suggests, but it is still structurally behind the engine.

### Implemented in the designer

- JSON template create/open/save via `Designer.NewTemplate`, `OpenTemplate`, `SaveTemplate`
- file dialogs via Wails
- element toolbox for `text`, `image`, `table`, `list`, `keyValueList`, `rectangle`, `line`
- drag and drop from toolbox to canvas
- element dragging and resize handles on canvas
- zoom, grid, snap-to-grid
- right-click layer ordering within the first section
- style manager for basic style editing
- property panels for the currently supported element types
- basic XML export via string concatenation in `Designer.ExportToXML`

### Not implemented or only stubbed

- real PDF preview; `GeneratePreview` writes XML to a temp file and stops there
- export save flow; toolbar export only shows an alert and logs XML
- multi-section editing; the UI operates on `sections[0]`
- header/footer editing
- document metadata editing
- font management
- data schema browsing or sample data support
- validation against the engine parser or schema

## Core Finding

The main blocker is not a missing widget. The blocker is that the designer's template model is still a simplified absolute-position canvas model, while `reportgo` is now a richer document model with flow containers, conditional logic, loops, style inheritance, reusable fonts, and header/footer sections.

If UI work continues on top of the current model, the designer will keep exporting XML that only partially matches the engine.

The first priority must be model and export correctness.

## Discrepancy Analysis

## 1. Template model mismatch

### Engine supports

- document orientation, unit, format, margins, custom size
- metadata
- fonts
- styles with `extends`
- header and footer
- sections with `pageBreakBefore`, `pageBreakAfter`, `condition`, `loop`, `loopVariable`, `paddingLeft`
- ordered section elements including `row`, `rowgrid`, `spacer`, and `pageBreak`

### Designer currently models

- name, description, page size, orientation, margins
- flat sections with `id`, `name`, `elements`
- flat elements with `x`, `y`, `width`, `height`, and `properties`
- styles without inheritance

### Consequence

Large parts of the engine surface cannot be represented in designer state at all, so they also cannot be edited, exported, previewed, or round-tripped.

## 2. Existing XML export is not engine-accurate

The current `ExportToXML` implementation in `designer.go` hand-builds XML strings and does not map cleanly to the engine model.

### Confirmed export mismatches

- `text` export writes `height` and `fontSize` attributes, which are not part of the engine text model
- `list` export writes `x` and `y`, which are not part of the engine list model
- `keyValueList` export uses `dataSource`, `keyField`, `valueField`, and `separator`, but the engine model expects inline `<item>` entries plus width and alignment attributes
- `rectangle` export writes `fillColor` and `borderColor` as attributes, while the engine model uses nested RGB nodes and also supports `radius` and `borderWidth`
- `line` export emits `style` values like dashed and dotted plus opacity-like behavior in the canvas, but the engine line model only supports coordinates, color, width, condition, and spacingAfter
- styles are not exported at all
- fonts are not exported at all
- header and footer are not exported at all
- section attributes such as `condition`, `loop`, `loopVariable`, `paddingLeft`, `pageBreakBefore`, and `pageBreakAfter` are not exported
- row, rowgrid, spacer, and pageBreak are not exported because the designer cannot model them

### Consequence

Even templates that look valid in the designer can produce incomplete or invalid `reportgo` XML.

## 3. Current element editors do not match engine semantics

### Text

- designer exposes content, style, font size, and align
- engine also needs `wrap`, `condition`, and `spacingAfter`
- direct `fontSize` on the element is not part of the engine text model

### Image

- designer exposes only path
- engine also supports alignment and conditional rendering

### Table

- table support is the closest match
- still missing `condition`
- needs export and preview validation against real engine behavior

### List

- designer matches `items`, `bullet`, `indent`, `style`, `spacingAfter`
- still missing `condition`
- current export adds invalid positional attributes

### KeyValueList

- designer uses a higher-level data-source abstraction
- engine supports explicit inline items, `keyWidth`, `valueWidth`, `valueAlign`, and condition/spacingAfter
- current designer model cannot round-trip engine-native key/value list content

### Rectangle

- designer only supports fill and border color
- engine also supports `radius`, `borderWidth`, `condition`, and `spacingAfter`

### Line

- designer supports dashed, dotted, and opacity in the canvas
- engine does not support those concepts
- engine does support `spacingAfter`, which the designer does not currently expose

## 4. Canvas behavior does not match engine layout behavior

The designer is primarily an absolute-position editor. The engine is now a mixed model:

- some elements can be positioned
- many elements are flow-based
- sections can indent flow with `paddingLeft`
- rows and rowgrids are container-based flow layouts
- page breaks and spacing affect vertical flow

### Specific mismatch

The designer uses `-1` for auto position and auto size on the canvas. That is a local UI convention, not a `reportgo` XML concept. The export layer currently does not translate this convention into true engine semantics.

### Consequence

The canvas can no longer be treated as the source of truth for the engine template. It must become a view over a richer document model.

## 5. Frontend type definitions are already inconsistent with backend state

The Go backend `TemplateData` and the frontend `types.ts` `Template` shape do not match exactly:

- frontend `Template` uses `page.width`, `page.height`, and margin fields
- backend uses `pageSize`, `orientation`, and a `margins` map
- frontend `Section` is minimal and does not include section-level engine features

### Consequence

Type drift is already present. Adding more engine features without a shared schema will make the problem worse.

## 6. Latest engine additions not supported in the designer

From the current `reportgo` code and release history, the notable unsupported engine capabilities are:

- header/footer editing and export
- style inheritance via `extends`
- custom page size support
- fonts and embedded font declarations
- section conditions and loops
- section padding and page-break flags
- row container
- rowgrid container
- spacer element
- pageBreak element

## Implementation Principles

1. Fix model correctness before adding more surface UI.
2. Stop hand-assembling XML strings; export from structured models.
3. Separate engine-native features from designer-only conveniences.
4. Keep backward compatibility for existing designer JSON files through migration.
5. Preview and export must use the same underlying model and transformation path.

## Proposed Architecture Changes

## 1. Introduce a shared designer document model

Create a proper designer-side document schema that can fully represent the current engine surface.

### Required additions

- document metadata block
- document config with format, orientation, unit, margins, and custom size
- styles with `extends`
- fonts
- header
- footer
- sections with all engine attributes
- discriminated element types including containers

### Recommended approach

- define the canonical model in Go
- expose generated Wails bindings for the frontend
- mirror the same structure in TypeScript with strict tagged unions
- keep transient canvas-only fields separate from exportable template fields

### Acceptance criteria

- every engine-supported top-level template concept has a place in designer state
- frontend and backend types match exactly
- existing `.json` designer files can be migrated on load

## 2. Replace string-based export with model-based export

### Recommended approach

- create conversion code from designer document model to `reportgo/internal/models` compatible structures, or equivalent local DTOs with XML tags
- serialize with Go XML marshaling instead of manual string concatenation
- validate generated XML by loading it through the `reportgo` parser during tests

### Acceptance criteria

- exported XML round-trips through the engine parser
- no element writes unsupported attributes
- styles, sections, headers, footers, fonts, and container elements all export correctly

## 3. Split engine-native data from preview-only canvas state

### Recommended approach

- keep engine fields as the source of truth
- add optional UI state for selection, viewport, guides, and preview layout caches
- avoid encoding canvas-only concepts such as `-1` auto coordinates directly into exportable fields

### Acceptance criteria

- the designer can preview flow elements without inventing invalid template attributes
- export does not depend on canvas heuristics

## Phased Implementation Plan

## Phase 0: Model Alignment and Safety Net

Status: completed

### Work

- add `PLAN.md` driven implementation tracking
- define the new canonical template model in Go and TypeScript
- write migration code from current designer JSON into the new model
- add unit tests for model migration and XML export
- add fixture-based parity tests using current example templates from `reportgo/templates/examples`

### Files likely affected

- `designer.go`
- `frontend/src/types.ts`
- new shared model files in Go and TypeScript
- export and migration tests

### Outcome

The designer has a stable base for parity work.

## Phase 1: Correct Existing Features Before Adding New Ones

Status: completed

Completed so far:

- replaced manual XML string generation with structured XML export for the currently supported element set
- removed invalid export fields such as list coordinates and text `height`
- regenerated Wails bindings and cleaned up the frontend/backend model boundary
- aligned text, image, list, table, rectangle, and line editors with engine-supported properties such as `condition`, `wrap`, `align`, `spacingAfter`, `radius`, and `borderWidth`
- kept dashed, dotted, and opacity controls for lines as preview-only UI and made their non-exported status explicit in the editor
- switched key-value list authoring to engine-native inline items so export succeeds without lossy legacy conversion
- added export regression tests for every currently supported element type
- validated exported XML against the real `reportgo` parser
- replaced the toolbar's console-only XML export with an actual save-to-file export flow

### Work

- rebuild XML export for the currently supported elements so it matches engine semantics exactly
- remove unsupported export fields such as list coordinates and text `height`
- decide how to handle unsupported canvas-only line styles:
  - either remove dashed, dotted, and opacity from the designer for now
  - or clearly mark them as designer-only preview features and do not export them
- align text, image, list, table, rectangle, and line property panels with engine attributes
- export and render styles properly

### Acceptance criteria

- a template built only with the currently supported element set exports valid engine-compatible XML
- export tests cover every supported element type

## Phase 2: Top-Level Engine Parity

Status: completed

Completed:

- added MetadataEditor component for editing name, description, author, created, modified
- added PageSettingsEditor component with format, orientation, unit, margins, and custom size
- added `extends` dropdown to StyleManager with style inheritance support
- added FontManager component for declaring custom font definitions (name, family, style, file)
- added HeaderFooterEditor component for enabling/disabling header/footer regions and editing text, image, and line elements within them
- added SectionEditor component for editing section attributes: condition, loop, loopVariable, paddingLeft, pageBreakBefore, pageBreakAfter
- added SectionNav component for multi-section navigation with add, delete, reorder, and settings access
- updated DesignCanvas to use activeSectionIndex prop instead of hardcoded sections[0]
- updated App.vue to wire all new editors as modals, manage active section state, and pass fontFamilies to StyleManager
- updated Toolbar.vue with new buttons for Metadata, Page, Fonts, Header, Footer
- added 8 new export tests: metadata, page settings, custom page size, fonts, style extends, header/footer, section attributes, and multi-section engine validation
- all 18 tests pass; frontend builds cleanly (74 modules)

### Work

- add metadata editor
- add page settings editor with `format`, `orientation`, margins, and custom size
- add styles `extends` support in the style manager
- add font management UI and export
- add header/footer document regions and editing mode
- add section editor with:
  - `condition`
  - `loop`
  - `loopVariable`
  - `paddingLeft`
  - `pageBreakBefore`
  - `pageBreakAfter`
- add multi-section navigation instead of hard-coding `sections[0]`

### Acceptance criteria

- every current top-level engine block is editable in the designer
- header/footer content exports correctly
- section-level logic round-trips through export/import

## Phase 3: Add Missing Engine Elements ✅

### Work

- add toolbox, model, editor, export, and preview support for:
  - `row`
  - `rowgrid`
  - `spacer`
  - `pageBreak`
- add nested editing UI for row children and rowgrid columns
- update canvas preview so flow containers are rendered as containers, not flattened absolute items

### Design decisions required

- `row` should initially allow only `text` and `image` children, matching the engine
- `rowgrid` editing should be column-first, not freeform drag placement
- `pageBreak` should be represented as a structural flow marker, not a visible canvas box

### Acceptance criteria

- templates using row, rowgrid, spacer, and pageBreak can be authored and exported from the designer
- container previews follow engine ordering and sizing rules closely enough for authoring

## Phase 4: Rework KeyValueList and Flow Editing

### Work

- redesign key-value list editing around engine-native items
- optionally keep a higher-level data-bound helper mode, but compile it explicitly into engine-native items
- add support for `valueWidth`, `valueAlign`, `condition`, and spacing
- extend flow preview logic for wrapped text, spacingAfter, paddingLeft, and page breaks

### Acceptance criteria

- key-value list content is representable without lossy conversion
- flow preview behavior is consistent enough to catch layout issues before export

## Phase 5: Real Preview, Validation, and Import

### Work

- wire the Preview button to actual PDF generation through `reportgo`
- allow sample JSON data entry or file selection
- display parser and render errors in the UI
- add XML export-to-file flow
- add validation mode that loads exported XML with the engine before saving or previewing
- add XML import support for existing `reportgo` templates where feasible

### Acceptance criteria

- preview uses the same export path as final XML generation
- invalid templates fail with actionable errors
- existing engine templates can be brought into the designer at least for the supported subset

## Phase 6: UX and Productivity Improvements

These are useful, but they should follow parity work, not precede it.

### Work

- undo/redo
- multi-select
- alignment and distribution tools
- copy/paste/duplicate
- recent files
- asset browser for images and fonts
- data field picker and helper browser

## Recommended Order of Delivery

1. Phase 0 and Phase 1
2. Phase 2
3. Phase 3
4. Phase 4
5. Phase 5
6. Phase 6

This order ensures the designer stops producing mismatched XML before adding more UI complexity.

## Concrete First Sprint

The first sprint should not try to add every new engine feature. It should remove the structural blockers.

### Sprint 1 scope

- define the canonical document model
- align frontend and backend types
- add migration from current JSON templates
- replace manual XML string generation
- add export correctness tests for existing supported elements
- make export save to a file instead of alerting only

### Sprint 1 success criteria

- exported templates for currently supported elements load in `reportgo` without schema/model mismatches
- the codebase is ready to add header/footer, section logic, and container elements without another model rewrite

## Feature Checklist for Full Engine Support

- metadata
- document custom size
- fonts
- styles with `extends`
- header
- footer
- section conditions
- section loops
- section paddingLeft
- section page break flags
- text condition, wrap, spacingAfter
- image condition and align
- table condition
- list condition
- keyValueList engine-native items and widths
- line spacingAfter
- rectangle radius and borderWidth
- row
- rowgrid
- spacer
- pageBreak
- real preview
- validation against the engine

## Non-Goals for the Parity Project

- inventing designer-only XML features not supported by `reportgo`
- keeping preview-only visual effects that cannot export cleanly without clearly labeling them as non-exportable
- optimizing canvas polish before export correctness and model parity are in place