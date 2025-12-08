package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Designer handles report template design operations
type Designer struct {
	ctx         context.Context
	currentFile string
}

// NewDesigner creates a new Designer instance
func NewDesigner() *Designer {
	return &Designer{}
}

// Startup is called when the app starts
func (d *Designer) Startup(ctx context.Context) {
	d.ctx = ctx
}

// TemplateElement represents a single element in the template
type TemplateElement struct {
	ID         string                 `json:"id"`
	Type       string                 `json:"type"`
	X          float64                `json:"x"`
	Y          float64                `json:"y"`
	Width      float64                `json:"width"`
	Height     float64                `json:"height"`
	Properties map[string]interface{} `json:"properties"`
}

// TemplateSection represents a section in the template
type TemplateSection struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Elements []TemplateElement `json:"elements"`
}

// Style defines a text style
type Style struct {
	Name       string  `json:"name"`
	FontFamily string  `json:"fontFamily,omitempty"`
	FontSize   int     `json:"fontSize,omitempty"`
	FontStyle  string  `json:"fontStyle,omitempty"` // '', 'B', 'I', 'BI'
	TextColor  string  `json:"textColor,omitempty"` // hex color
	FillColor  string  `json:"fillColor,omitempty"` // hex color
	Align      string  `json:"align,omitempty"`     // 'L', 'C', 'R'
	LineHeight float64 `json:"lineHeight,omitempty"`
}

// TemplateData represents the full template structure for the designer
type TemplateData struct {
	Name        string             `json:"name"`
	Description string             `json:"description"`
	PageSize    string             `json:"pageSize"`
	Orientation string             `json:"orientation"`
	Margins     map[string]float64 `json:"margins"`
	Sections    []TemplateSection  `json:"sections"`
	Styles      []Style            `json:"styles"`
}

// NewTemplate creates a new empty template
func (d *Designer) NewTemplate() *TemplateData {
	d.currentFile = ""
	return &TemplateData{
		Name:        "Untitled Report",
		Description: "",
		PageSize:    "A4",
		Orientation: "portrait",
		Margins: map[string]float64{
			"top":    15,
			"right":  15,
			"bottom": 15,
			"left":   15,
		},
		Sections: []TemplateSection{
			{
				ID:       "section_1",
				Name:     "Main Section",
				Elements: []TemplateElement{},
			},
		},
		Styles: []Style{
			{
				Name:       "body",
				FontFamily: "Arial",
				FontSize:   10,
				FontStyle:  "",
				TextColor:  "#000000",
				Align:      "L",
				LineHeight: 1.2,
			},
			{
				Name:       "heading1",
				FontFamily: "Arial",
				FontSize:   18,
				FontStyle:  "B",
				TextColor:  "#000000",
				Align:      "L",
				LineHeight: 1.4,
			},
			{
				Name:       "heading2",
				FontFamily: "Arial",
				FontSize:   14,
				FontStyle:  "B",
				TextColor:  "#000000",
				Align:      "L",
				LineHeight: 1.3,
			},
			{
				Name:       "title",
				FontFamily: "Arial",
				FontSize:   24,
				FontStyle:  "B",
				TextColor:  "#000000",
				Align:      "C",
				LineHeight: 1.5,
			},
		},
	}
}

// OpenTemplate opens an existing template file
func (d *Designer) OpenTemplate(filePath string) (*TemplateData, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// For now, parse as JSON (we can add XML support later)
	var template TemplateData
	if err := json.Unmarshal(data, &template); err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	d.currentFile = filePath
	return &template, nil
}

// OpenFileDialog shows the open file dialog
func (d *Designer) OpenFileDialog() (string, error) {
	filePath, err := runtime.OpenFileDialog(d.ctx, runtime.OpenDialogOptions{
		Title: "Open Template",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "ReportGo Templates (*.json)",
				Pattern:     "*.json",
			},
			{
				DisplayName: "All Files (*.*)",
				Pattern:     "*.*",
			},
		},
	})
	if err != nil {
		return "", err
	}
	return filePath, nil
}

// SaveTemplate saves the template to a file
func (d *Designer) SaveTemplate(filePath string, template *TemplateData) error {
	data, err := json.MarshalIndent(template, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to serialize template: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	d.currentFile = filePath
	return nil
}

// SaveFileDialog shows the save file dialog
func (d *Designer) SaveFileDialog(defaultFilename string) (string, error) {
	filePath, err := runtime.SaveFileDialog(d.ctx, runtime.SaveDialogOptions{
		Title:           "Save Template",
		DefaultFilename: defaultFilename,
		Filters: []runtime.FileFilter{
			{
				DisplayName: "ReportGo Templates (*.json)",
				Pattern:     "*.json",
			},
			{
				DisplayName: "All Files (*.*)",
				Pattern:     "*.*",
			},
		},
	})
	if err != nil {
		return "", err
	}
	return filePath, nil
}

// GetCurrentFile returns the current file path
func (d *Designer) GetCurrentFile() string {
	return d.currentFile
}

// ExportToXML exports the template to ReportGo XML format
func (d *Designer) ExportToXML(template *TemplateData) (string, error) {
	// TODO: Convert TemplateData to XML format compatible with ReportGo
	xml := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<report xmlns="http://reportgo.io/schema/v1" version="1.0">
    <metadata>
        <name>%s</name>
        <description>%s</description>
    </metadata>
    <document orientation="%s" unit="mm" format="%s">
        <margins top="%.0f" right="%.0f" bottom="%.0f" left="%.0f"/>
    </document>
    <sections>
`, template.Name, template.Description, template.Orientation, template.PageSize,
		template.Margins["top"], template.Margins["right"],
		template.Margins["bottom"], template.Margins["left"])

	for _, section := range template.Sections {
		xml += fmt.Sprintf(`        <section name="%s">
`, section.Name)
		for _, elem := range section.Elements {
			xml += d.elementToXML(elem)
		}
		xml += `        </section>
`
	}

	xml += `    </sections>
</report>`

	return xml, nil
}

// elementToXML converts a template element to XML
func (d *Designer) elementToXML(elem TemplateElement) string {
	switch elem.Type {
	case "text":
		content := ""
		if c, ok := elem.Properties["content"].(string); ok {
			content = c
		}
		style := ""
		if s, ok := elem.Properties["style"].(string); ok && s != "" {
			style = fmt.Sprintf(` style="%s"`, s)
		}
		align := ""
		if a, ok := elem.Properties["align"].(string); ok && a != "" {
			align = fmt.Sprintf(` align="%s"`, a)
		}
		fontSize := ""
		if fs, ok := elem.Properties["fontSize"].(float64); ok && fs > 0 {
			fontSize = fmt.Sprintf(` fontSize="%.0f"`, fs)
		}
		return fmt.Sprintf(`            <text x="%.0f" y="%.0f" width="%.0f" height="%.0f"%s%s%s>%s</text>
`, elem.X, elem.Y, elem.Width, elem.Height, style, align, fontSize, content)

	case "image":
		path := ""
		if p, ok := elem.Properties["path"].(string); ok {
			path = p
		}
		return fmt.Sprintf(`            <image path="%s" x="%.0f" y="%.0f" width="%.0f" height="%.0f"/>
`, path, elem.X, elem.Y, elem.Width, elem.Height)

	case "table":
		dataSource := "{{.Data}}"
		if ds, ok := elem.Properties["dataSource"].(string); ok && ds != "" {
			dataSource = ds
		}

		// Build attributes
		attrs := ""
		if hs, ok := elem.Properties["headerStyle"].(string); ok && hs != "" {
			attrs += fmt.Sprintf(` headerStyle="%s"`, hs)
		}
		if cs, ok := elem.Properties["cellStyle"].(string); ok && cs != "" {
			attrs += fmt.Sprintf(` cellStyle="%s"`, cs)
		}
		if border, ok := elem.Properties["border"].(bool); ok {
			attrs += fmt.Sprintf(` border="%t"`, border)
		}
		if sa, ok := elem.Properties["spacingAfter"].(float64); ok && sa > 0 {
			attrs += fmt.Sprintf(` spacingAfter="%.0f"`, sa)
		}

		xml := fmt.Sprintf(`            <table dataSource="%s"%s>
`, dataSource, attrs)

		// Add alternate row color if exists
		if arc, ok := elem.Properties["alternateRowColor"].(map[string]interface{}); ok {
			r := int(arc["r"].(float64))
			g := int(arc["g"].(float64))
			b := int(arc["b"].(float64))
			xml += fmt.Sprintf(`                <alternateRowColor r="%d" g="%d" b="%d"/>
`, r, g, b)
		}

		// Add columns
		xml += `                <columns>
`
		if cols, ok := elem.Properties["columns"].([]interface{}); ok && len(cols) > 0 {
			for _, col := range cols {
				if colMap, ok := col.(map[string]interface{}); ok {
					header := colMap["header"].(string)
					field := colMap["field"].(string)
					width := colMap["width"].(float64)
					align := "L"
					if a, ok := colMap["align"].(string); ok && a != "" {
						align = a
					}
					format := ""
					if f, ok := colMap["format"].(string); ok && f != "" {
						format = fmt.Sprintf(` format="%s"`, f)
					}
					// Handle auto-width (-1) - omit width attribute for auto-sizing
					widthAttr := ""
					if width != -1 {
						widthAttr = fmt.Sprintf(` width="%.0f"`, width)
					}
					xml += fmt.Sprintf(`                    <column header="%s" field="%s"%s align="%s"%s/>
`, header, field, widthAttr, align, format)
				}
			}
		} else {
			// Default column if none specified
			xml += `                    <column header="Column 1" field="col1" width="60" align="L"/>
`
		}
		xml += `                </columns>
            </table>
`
		return xml

	case "list":
		items := ""
		if i, ok := elem.Properties["items"].(string); ok {
			items = i
		}
		bullet := "•"
		if b, ok := elem.Properties["bullet"].(string); ok && b != "" {
			bullet = b
		}
		indent := 10.0
		if ind, ok := elem.Properties["indent"].(float64); ok {
			indent = ind
		}
		style := ""
		if s, ok := elem.Properties["style"].(string); ok && s != "" {
			style = fmt.Sprintf(` style="%s"`, s)
		}
		return fmt.Sprintf(`            <list items="%s" bullet="%s" indent="%.0f" x="%.0f" y="%.0f"%s/>
`, items, bullet, indent, elem.X, elem.Y, style)

	case "keyValueList":
		dataSource := ""
		if ds, ok := elem.Properties["dataSource"].(string); ok {
			dataSource = ds
		}
		keyField := "key"
		if kf, ok := elem.Properties["keyField"].(string); ok && kf != "" {
			keyField = kf
		}
		valueField := "value"
		if vf, ok := elem.Properties["valueField"].(string); ok && vf != "" {
			valueField = vf
		}
		separator := ":"
		if sep, ok := elem.Properties["separator"].(string); ok && sep != "" {
			separator = sep
		}
		style := ""
		if s, ok := elem.Properties["style"].(string); ok && s != "" {
			style = fmt.Sprintf(` style="%s"`, s)
		}
		return fmt.Sprintf(`            <keyValueList dataSource="%s" keyField="%s" valueField="%s" separator="%s" x="%.0f" y="%.0f"%s/>
`, dataSource, keyField, valueField, separator, elem.X, elem.Y, style)

	case "rectangle":
		fillColor := ""
		if fc, ok := elem.Properties["fillColor"].(string); ok {
			fillColor = fmt.Sprintf(` fillColor="%s"`, fc)
		}
		borderColor := ""
		if bc, ok := elem.Properties["borderColor"].(string); ok {
			borderColor = fmt.Sprintf(` borderColor="%s"`, bc)
		}
		return fmt.Sprintf(`            <rectangle x="%.0f" y="%.0f" width="%.0f" height="%.0f"%s%s/>
`, elem.X, elem.Y, elem.Width, elem.Height, fillColor, borderColor)

	case "line":
		color := "#000000"
		if c, ok := elem.Properties["color"].(string); ok {
			color = c
		}
		thickness := 1.0
		if t, ok := elem.Properties["thickness"].(float64); ok {
			thickness = t
		}
		lineStyle := ""
		if ls, ok := elem.Properties["lineStyle"].(string); ok && ls != "solid" {
			lineStyle = fmt.Sprintf(` style="%s"`, ls)
		}
		return fmt.Sprintf(`            <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" color="%s" width="%.1f"%s/>
`, elem.X, elem.Y, elem.X+elem.Width, elem.Y, color, thickness, lineStyle)

	default:
		return ""
	}
}

// GeneratePreview generates a PDF preview and returns the file path
func (d *Designer) GeneratePreview(template *TemplateData) (string, error) {
	// Export to XML
	xmlContent, err := d.ExportToXML(template)
	if err != nil {
		return "", err
	}

	// Write to temp file
	tempDir := os.TempDir()
	xmlPath := filepath.Join(tempDir, "preview_template.xml")
	if err := os.WriteFile(xmlPath, []byte(xmlContent), 0644); err != nil {
		return "", err
	}

	// TODO: Use ReportGo engine to generate PDF
	// For now, return the XML path
	return xmlPath, nil
}

// GetAvailableFonts returns a list of available fonts
func (d *Designer) GetAvailableFonts() []string {
	return []string{
		"Arial",
		"Helvetica",
		"Times",
		"Courier",
		"Arial Unicode MS",
	}
}

// GetElementTypes returns available element types
func (d *Designer) GetElementTypes() []map[string]string {
	return []map[string]string{
		{"type": "text", "label": "Text", "icon": "text"},
		{"type": "image", "label": "Image", "icon": "image"},
		{"type": "table", "label": "Table", "icon": "table"},
		{"type": "list", "label": "List", "icon": "list"},
		{"type": "keyValueList", "label": "Key-Value List", "icon": "list-check"},
		{"type": "rectangle", "label": "Rectangle", "icon": "square"},
		{"type": "line", "label": "Line", "icon": "minus"},
	}
}
