package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/dannyswat/reportgo/pkg/reportgo"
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

// NewTemplate creates a new empty template
func (d *Designer) NewTemplate() *TemplateData {
	d.currentFile = ""
	return newDefaultTemplateData()
}

// OpenTemplate opens an existing template file
func (d *Designer) OpenTemplate(filePath string) (*TemplateData, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	template, err := parseTemplateDataJSON(data)
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	d.currentFile = filePath
	return template, nil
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
	template = normalizeTemplateData(template)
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

// ExportFileDialog shows the save dialog for XML exports.
func (d *Designer) ExportFileDialog(defaultFilename string) (string, error) {
	filePath, err := runtime.SaveFileDialog(d.ctx, runtime.SaveDialogOptions{
		Title:           "Export ReportGo XML",
		DefaultFilename: defaultFilename,
		Filters: []runtime.FileFilter{
			{
				DisplayName: "ReportGo XML (*.xml)",
				Pattern:     "*.xml",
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
	return exportTemplateToXML(template)
}

// ExportTemplateFile exports the template to validated ReportGo XML on disk.
func (d *Designer) ExportTemplateFile(filePath string, template *TemplateData) error {
	xmlContent, err := d.ExportToXML(template)
	if err != nil {
		return err
	}
	if err := validateExportedXML(xmlContent); err != nil {
		return err
	}
	if err := os.WriteFile(filePath, []byte(xmlContent), 0644); err != nil {
		return fmt.Errorf("failed to write export file: %w", err)
	}
	return nil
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

func validateExportedXML(xmlContent string) error {
	engine := reportgo.New()
	if err := engine.LoadTemplateFromString(xmlContent); err != nil {
		return fmt.Errorf("exported XML failed ReportGo validation: %w", err)
	}
	return nil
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
		{"type": "row", "label": "Row", "icon": "columns"},
		{"type": "rowgrid", "label": "Row Grid", "icon": "grid"},
		{"type": "spacer", "label": "Spacer", "icon": "arrow-down-up"},
		{"type": "pageBreak", "label": "Page Break", "icon": "scissors"},
	}
}
