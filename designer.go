package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Designer handles report template design operations
type Designer struct {
	currentFile string
}

// NewDesigner creates a new Designer instance
func NewDesigner() *Designer {
	return &Designer{}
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

// TemplateData represents the full template structure for the designer
type TemplateData struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	PageSize    string            `json:"pageSize"`
	Orientation string            `json:"orientation"`
	Margins     map[string]float64 `json:"margins"`
	Sections    []TemplateSection `json:"sections"`
	Styles      map[string]interface{} `json:"styles"`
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
		Styles: make(map[string]interface{}),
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
		if s, ok := elem.Properties["style"].(string); ok {
			style = fmt.Sprintf(` style="%s"`, s)
		}
		return fmt.Sprintf(`            <text%s>%s</text>
`, style, content)
	case "image":
		path := ""
		if p, ok := elem.Properties["path"].(string); ok {
			path = p
		}
		return fmt.Sprintf(`            <image path="%s" width="%.0f" height="%.0f"/>
`, path, elem.Width, elem.Height)
	case "table":
		return `            <table dataSource="{{.Data}}">
                <columns>
                    <column header="Column 1" field="col1" width="60"/>
                </columns>
            </table>
`
	case "rectangle":
		return fmt.Sprintf(`            <rectangle x="%.0f" y="%.0f" width="%.0f" height="%.0f"/>
`, elem.X, elem.Y, elem.Width, elem.Height)
	case "line":
		return fmt.Sprintf(`            <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f"/>
`, elem.X, elem.Y, elem.X+elem.Width, elem.Y)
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
