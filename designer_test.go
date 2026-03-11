package main

import (
	"os"
	"strings"
	"testing"

	"github.com/dannyswat/reportgo/pkg/reportgo"
)

func assertContainsAll(t *testing.T, haystack string, needles []string) {
	t.Helper()
	for _, needle := range needles {
		if !strings.Contains(haystack, needle) {
			t.Fatalf("expected XML to contain %q\nXML:\n%s", needle, haystack)
		}
	}
}

func assertContainsNone(t *testing.T, haystack string, needles []string) {
	t.Helper()
	for _, needle := range needles {
		if strings.Contains(haystack, needle) {
			t.Fatalf("expected XML not to contain %q\nXML:\n%s", needle, haystack)
		}
	}
}

func TestParseTemplateDataJSONMigratesLegacyFormat(t *testing.T) {
	legacy := []byte(`{
		"name": "Legacy Report",
		"description": "legacy shape",
		"pageSize": "Letter",
		"orientation": "landscape",
		"margins": {"top": 10, "right": 11, "bottom": 12, "left": 13},
		"sections": [{"id": "section_1", "name": "Main", "elements": []}],
		"styles": [{"name": "body", "fontFamily": "Arial", "fontSize": 10}]
	}`)

	template, err := parseTemplateDataJSON(legacy)
	if err != nil {
		t.Fatalf("parseTemplateDataJSON returned error: %v", err)
	}

	if template.Metadata.Name != "Legacy Report" {
		t.Fatalf("expected migrated metadata name, got %q", template.Metadata.Name)
	}
	if template.Metadata.Description != "legacy shape" {
		t.Fatalf("expected migrated description, got %q", template.Metadata.Description)
	}
	if template.Document.Format != "Letter" {
		t.Fatalf("expected migrated format, got %q", template.Document.Format)
	}
	if template.Document.Orientation != "landscape" {
		t.Fatalf("expected migrated orientation, got %q", template.Document.Orientation)
	}
	if template.Document.Margins.Left != 13 {
		t.Fatalf("expected migrated left margin, got %v", template.Document.Margins.Left)
	}
}

func TestExportToXMLUsesStructuredEngineCompatibleFields(t *testing.T) {
	template := newDefaultTemplateData()
	template.Metadata.Name = "Structured Export"
	template.Metadata.Description = "check export"
	template.Styles = []Style{{
		Name:       "body",
		FontFamily: "Arial",
		FontSize:   10,
		TextColor:  "#112233",
		FillColor:  "#ddeeff",
		Align:      "L",
		LineHeight: 1.2,
	}}
	template.Sections[0].Condition = "{{.Show}}"
	template.Sections[0].Elements = []TemplateElement{
		{
			ID:     "text_1",
			Type:   "text",
			X:      10,
			Y:      20,
			Width:  80,
			Height: 30,
			Properties: map[string]interface{}{
				"content":      "Hello",
				"style":        "body",
				"align":        "L",
				"spacingAfter": 4,
				"wrap":         true,
				"fontSize":     99,
			},
		},
		{
			ID:     "line_1",
			Type:   "line",
			X:      5,
			Y:      40,
			Width:  50,
			Height: 1,
			Properties: map[string]interface{}{
				"color":        "#000000",
				"thickness":    0.5,
				"lineStyle":    "dashed",
				"spacingAfter": 2,
			},
		},
	}

	xmlOutput, err := exportTemplateToXML(template)
	if err != nil {
		t.Fatalf("exportTemplateToXML returned error: %v", err)
	}

	checks := []string{
		"<styles>",
		"<style name=\"body\">",
		"<section name=\"Main Section\" condition=\"{{.Show}}\">",
		"<text spacingAfter=\"4\" style=\"body\" x=\"10\" y=\"20\" width=\"80\" align=\"L\" wrap=\"true\">Hello</text>",
		"<line spacingAfter=\"2\" x1=\"5\" y1=\"40\" x2=\"55\" y2=\"40\" color=\"#000000\" width=\"0.5\"></line>",
	}
	assertContainsAll(t, xmlOutput, checks)

	unwanted := []string{
		"fontSize=\"99\"",
		"height=\"30\"",
		"style=\"dashed\"",
	}
	assertContainsNone(t, xmlOutput, unwanted)
}

func TestExportToXMLRejectsLegacyKeyValueListBinding(t *testing.T) {
	template := newDefaultTemplateData()
	template.Sections[0].Elements = []TemplateElement{{
		ID:     "kv_1",
		Type:   "keyValueList",
		X:      0,
		Y:      0,
		Width:  100,
		Height: 20,
		Properties: map[string]interface{}{
			"dataSource": "{{.Pairs}}",
			"keyField":   "key",
			"valueField": "value",
		},
	}}

	_, err := exportTemplateToXML(template)
	if err == nil {
		t.Fatal("expected exportTemplateToXML to reject legacy keyValueList binding")
	}
	if !strings.Contains(err.Error(), "legacy keyValueList dataSource export") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExportToXMLSupportsEngineNativeKeyValueListItems(t *testing.T) {
	template := newDefaultTemplateData()
	template.Sections[0].Elements = []TemplateElement{{
		ID:     "kv_1",
		Type:   "keyValueList",
		X:      0,
		Y:      0,
		Width:  100,
		Height: 20,
		Properties: map[string]interface{}{
			"style":        "body",
			"keyWidth":     40,
			"valueWidth":   60,
			"valueAlign":   "R",
			"condition":    "{{.ShowDetails}}",
			"spacingAfter": 3,
			"items": []interface{}{
				map[string]interface{}{"key": "Name", "value": "Alice"},
				map[string]interface{}{"key": "Role", "value": "Engineer"},
			},
		},
	}}

	xmlOutput, err := exportTemplateToXML(template)
	if err != nil {
		t.Fatalf("exportTemplateToXML returned error: %v", err)
	}

	checks := []string{
		"<keyValueList condition=\"{{.ShowDetails}}\" spacingAfter=\"3\" style=\"body\" keyWidth=\"40\" valueWidth=\"60\" valueAlign=\"R\">",
		"<item key=\"Name\" value=\"Alice\"></item>",
		"<item key=\"Role\" value=\"Engineer\"></item>",
	}
	assertContainsAll(t, xmlOutput, checks)
}

func TestExportToXMLSupportsImageSemantics(t *testing.T) {
	template := newDefaultTemplateData()
	template.Sections[0].Elements = []TemplateElement{{
		ID:     "image_1",
		Type:   "image",
		X:      12,
		Y:      18,
		Width:  45,
		Height: 30,
		Properties: map[string]interface{}{
			"path":         "images/logo.png",
			"align":        "C",
			"condition":    "{{.ShowImage}}",
			"spacingAfter": 6,
		},
	}}

	xmlOutput, err := exportTemplateToXML(template)
	if err != nil {
		t.Fatalf("exportTemplateToXML returned error: %v", err)
	}

	assertContainsAll(t, xmlOutput, []string{
		"<image condition=\"{{.ShowImage}}\" spacingAfter=\"6\" path=\"images/logo.png\" x=\"12\" y=\"18\" width=\"45\" height=\"30\" align=\"C\"></image>",
	})
}

func TestExportToXMLSupportsListSemantics(t *testing.T) {
	template := newDefaultTemplateData()
	template.Sections[0].Elements = []TemplateElement{{
		ID:     "list_1",
		Type:   "list",
		X:      10,
		Y:      12,
		Width:  100,
		Height: 20,
		Properties: map[string]interface{}{
			"items":        "{{.Items}}",
			"style":        "body",
			"bullet":       "-",
			"indent":       8,
			"condition":    "{{.ShowList}}",
			"spacingAfter": 5,
		},
	}}

	xmlOutput, err := exportTemplateToXML(template)
	if err != nil {
		t.Fatalf("exportTemplateToXML returned error: %v", err)
	}

	assertContainsAll(t, xmlOutput, []string{
		"<list condition=\"{{.ShowList}}\" spacingAfter=\"5\" items=\"{{.Items}}\" style=\"body\" bullet=\"-\" indent=\"8\"></list>",
	})
	assertContainsNone(t, xmlOutput, []string{"<list x=", "<list y="})
}

func TestExportToXMLSupportsRectangleSemantics(t *testing.T) {
	template := newDefaultTemplateData()
	template.Sections[0].Elements = []TemplateElement{{
		ID:     "rect_1",
		Type:   "rectangle",
		X:      15,
		Y:      22,
		Width:  90,
		Height: 25,
		Properties: map[string]interface{}{
			"condition":    "{{.ShowBox}}",
			"spacingAfter": 4,
			"radius":       2,
			"fillColor":    "#abcdef",
			"borderColor":  "#123456",
			"borderWidth":  0.5,
		},
	}}

	xmlOutput, err := exportTemplateToXML(template)
	if err != nil {
		t.Fatalf("exportTemplateToXML returned error: %v", err)
	}

	assertContainsAll(t, xmlOutput, []string{
		"<rectangle condition=\"{{.ShowBox}}\" spacingAfter=\"4\" x=\"15\" y=\"22\" width=\"90\" height=\"25\">",
		"<radius>2</radius>",
		"<fillColor r=\"171\" g=\"205\" b=\"239\"></fillColor>",
		"<borderColor r=\"18\" g=\"52\" b=\"86\"></borderColor>",
		"<borderWidth>0.5</borderWidth>",
	})
}

func TestExportToXMLSupportsTableSemantics(t *testing.T) {
	template := newDefaultTemplateData()
	template.Sections[0].Elements = []TemplateElement{{
		ID:     "table_1",
		Type:   "table",
		X:      0,
		Y:      0,
		Width:  100,
		Height: 40,
		Properties: map[string]interface{}{
			"condition":         "{{.ShowTable}}",
			"spacingAfter":      7,
			"dataSource":        "{{.Rows}}",
			"headerStyle":       "heading1",
			"cellStyle":         "body",
			"border":            true,
			"alternateRowColor": map[string]interface{}{"r": 240.0, "g": 241.0, "b": 242.0},
			"columns": []interface{}{
				map[string]interface{}{"header": "Item", "field": "item", "width": 40.0, "align": "L", "format": ""},
				map[string]interface{}{"header": "Amount", "field": "amount", "width": -1.0, "align": "R", "format": "currency"},
			},
		},
	}}

	xmlOutput, err := exportTemplateToXML(template)
	if err != nil {
		t.Fatalf("exportTemplateToXML returned error: %v", err)
	}

	assertContainsAll(t, xmlOutput, []string{
		"<table condition=\"{{.ShowTable}}\" spacingAfter=\"7\" dataSource=\"{{.Rows}}\" headerStyle=\"heading1\" cellStyle=\"body\" border=\"true\">",
		"<alternateRowColor r=\"240\" g=\"241\" b=\"242\"></alternateRowColor>",
		"<column header=\"Item\" field=\"item\" width=\"40\" align=\"L\"></column>",
		"<column header=\"Amount\" field=\"amount\" align=\"R\" format=\"currency\"></column>",
	})
	assertContainsNone(t, xmlOutput, []string{"field=\"amount\" width=\"-1\""})
}

func TestExportToXMLLoadsInReportGoEngine(t *testing.T) {
	template := newDefaultTemplateData()
	template.Metadata.Name = "Phase 1 Validation"
	template.Sections[0].Condition = "{{.ShowSection}}"
	template.Sections[0].Elements = []TemplateElement{
		{
			ID:     "text_1",
			Type:   "text",
			X:      10,
			Y:      12,
			Width:  90,
			Height: 10,
			Properties: map[string]interface{}{
				"content":      "Hello",
				"style":        "body",
				"align":        "L",
				"wrap":         true,
				"spacingAfter": 4,
			},
		},
		{
			ID:     "image_1",
			Type:   "image",
			X:      20,
			Y:      30,
			Width:  25,
			Height: 15,
			Properties: map[string]interface{}{
				"path":      "images/logo.png",
				"align":     "C",
				"condition": "{{.ShowImage}}",
			},
		},
		{
			ID:     "table_1",
			Type:   "table",
			X:      0,
			Y:      0,
			Width:  100,
			Height: 30,
			Properties: map[string]interface{}{
				"dataSource":  "{{.Rows}}",
				"headerStyle": "heading1",
				"cellStyle":   "body",
				"border":      true,
				"condition":   "{{.ShowTable}}",
				"columns": []interface{}{
					map[string]interface{}{"header": "Name", "field": "name", "width": 40.0, "align": "L", "format": ""},
					map[string]interface{}{"header": "Amount", "field": "amount", "width": -1.0, "align": "R", "format": "currency"},
				},
			},
		},
		{
			ID:     "list_1",
			Type:   "list",
			X:      0,
			Y:      0,
			Width:  -1,
			Height: 0,
			Properties: map[string]interface{}{
				"items":        "{{.Items}}",
				"style":        "body",
				"bullet":       "•",
				"indent":       10,
				"condition":    "{{.ShowList}}",
				"spacingAfter": 3,
			},
		},
		{
			ID:     "kv_1",
			Type:   "keyValueList",
			X:      0,
			Y:      0,
			Width:  -1,
			Height: 0,
			Properties: map[string]interface{}{
				"style":        "body",
				"keyWidth":     35,
				"valueWidth":   60,
				"valueAlign":   "L",
				"spacingAfter": 2,
				"items": []interface{}{
					map[string]interface{}{"key": "Name", "value": "Alice"},
					map[string]interface{}{"key": "Role", "value": "Engineer"},
				},
			},
		},
		{
			ID:     "rect_1",
			Type:   "rectangle",
			X:      15,
			Y:      65,
			Width:  50,
			Height: 18,
			Properties: map[string]interface{}{
				"fillColor":   "#eeeeee",
				"borderColor": "#333333",
				"borderWidth": 0.5,
				"radius":      2,
			},
		},
		{
			ID:     "line_1",
			Type:   "line",
			X:      10,
			Y:      90,
			Width:  70,
			Height: 1,
			Properties: map[string]interface{}{
				"color":        "#000000",
				"thickness":    0.5,
				"spacingAfter": 2,
			},
		},
	}

	xmlOutput, err := exportTemplateToXML(template)
	if err != nil {
		t.Fatalf("exportTemplateToXML returned error: %v", err)
	}

	engine := reportgo.New()
	if err := engine.LoadTemplateFromString(xmlOutput); err != nil {
		t.Fatalf("expected exported XML to load in reportgo, got error: %v\nXML:\n%s", err, xmlOutput)
	}
}

func TestExportTemplateFileWritesValidatedXML(t *testing.T) {
	designer := NewDesigner()
	template := newDefaultTemplateData()
	template.Sections[0].Elements = []TemplateElement{{
		ID:     "text_1",
		Type:   "text",
		X:      10,
		Y:      12,
		Width:  80,
		Height: 10,
		Properties: map[string]interface{}{
			"content": "Saved export",
		},
	}}

	exportPath := t.TempDir() + "/report.xml"
	if err := designer.ExportTemplateFile(exportPath, template); err != nil {
		t.Fatalf("ExportTemplateFile returned error: %v", err)
	}

	data, err := os.ReadFile(exportPath)
	if err != nil {
		t.Fatalf("failed to read exported XML: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("expected exported XML file to be non-empty")
	}
	if err := validateExportedXML(string(data)); err != nil {
		t.Fatalf("expected exported XML file to validate, got: %v", err)
	}
}

// --- Phase 2 tests ---

func TestExportMetadata(t *testing.T) {
	template := newDefaultTemplateData()
	template.Metadata = TemplateMetadata{
		Name:        "My Report",
		Description: "A report description",
		Author:      "Danny",
		Created:     "2025-01-01",
		Modified:    "2025-06-15",
	}

	xmlOutput, err := exportTemplateToXML(template)
	if err != nil {
		t.Fatalf("exportTemplateToXML returned error: %v", err)
	}

	assertContainsAll(t, xmlOutput, []string{
		"<name>My Report</name>",
		"<description>A report description</description>",
		"<author>Danny</author>",
		"<created>2025-01-01</created>",
		"<modified>2025-06-15</modified>",
	})
}

func TestExportPageSettings(t *testing.T) {
	template := newDefaultTemplateData()
	template.Document = TemplateDocument{
		Orientation: "landscape",
		Unit:        "in",
		Format:      "Letter",
		Margins: TemplateMargins{
			Top: 1, Right: 1.5, Bottom: 1, Left: 1.5,
		},
	}

	xmlOutput, err := exportTemplateToXML(template)
	if err != nil {
		t.Fatalf("exportTemplateToXML returned error: %v", err)
	}

	assertContainsAll(t, xmlOutput, []string{
		`orientation="landscape"`,
		`unit="in"`,
		`format="Letter"`,
		`top="1"`,
		`right="1.5"`,
		`bottom="1"`,
		`left="1.5"`,
	})
}

func TestExportCustomPageSize(t *testing.T) {
	template := newDefaultTemplateData()
	template.Document.Format = "Custom"
	template.Document.CustomSize = &TemplateCustomSize{Width: 100, Height: 200}

	xmlOutput, err := exportTemplateToXML(template)
	if err != nil {
		t.Fatalf("exportTemplateToXML returned error: %v", err)
	}

	assertContainsAll(t, xmlOutput, []string{
		`<customSize width="100" height="200"></customSize>`,
	})
}

func TestExportFonts(t *testing.T) {
	template := newDefaultTemplateData()
	template.Fonts = []FontDefinition{
		{Name: "notosans", Family: "Noto Sans", Style: "", File: "fonts/NotoSans-Regular.ttf"},
		{Name: "notosans-bold", Family: "Noto Sans", Style: "B", File: "fonts/NotoSans-Bold.ttf"},
	}

	xmlOutput, err := exportTemplateToXML(template)
	if err != nil {
		t.Fatalf("exportTemplateToXML returned error: %v", err)
	}

	assertContainsAll(t, xmlOutput, []string{
		"<fonts>",
		`<font name="notosans" family="Noto Sans" file="fonts/NotoSans-Regular.ttf"></font>`,
		`<font name="notosans-bold" family="Noto Sans" style="B" file="fonts/NotoSans-Bold.ttf"></font>`,
	})
}

func TestExportStyleExtends(t *testing.T) {
	template := newDefaultTemplateData()
	template.Styles = []Style{
		{Name: "base", FontFamily: "Arial", FontSize: 10, TextColor: "#000000", Align: "L"},
		{Name: "accent", Extends: "base", TextColor: "#ff0000"},
	}

	xmlOutput, err := exportTemplateToXML(template)
	if err != nil {
		t.Fatalf("exportTemplateToXML returned error: %v", err)
	}

	assertContainsAll(t, xmlOutput, []string{
		`<style name="base">`,
		`<style name="accent" extends="base">`,
	})
}

func TestExportHeaderFooter(t *testing.T) {
	template := newDefaultTemplateData()
	template.Header = &TemplateStaticRegion{
		Enabled: true,
		Height:  15,
		Elements: []TemplateElement{
			{
				ID: "h_text_1", Type: "text", X: 15, Y: 8, Width: 60, Height: 10,
				Properties: map[string]interface{}{"content": "{{.CompanyName}}", "style": "header_style", "align": "L"},
			},
			{
				ID: "h_line_1", Type: "line", X: 15, Y: 14, Width: 165, Height: 0,
				Properties: map[string]interface{}{"color": "#003366", "thickness": 0.5},
			},
		},
	}
	template.Footer = &TemplateStaticRegion{
		Enabled: true,
		Height:  10,
		Elements: []TemplateElement{
			{
				ID: "f_text_1", Type: "text", X: 15, Y: 4, Width: 60, Height: 10,
				Properties: map[string]interface{}{"content": "Page {{.PageNumber}}", "style": "footer_style", "align": "C"},
			},
		},
	}
	template.Styles = append(template.Styles,
		Style{Name: "header_style", FontFamily: "Arial", FontSize: 9, TextColor: "#003366"},
		Style{Name: "footer_style", FontFamily: "Arial", FontSize: 8, TextColor: "#808080", Align: "C"},
	)

	xmlOutput, err := exportTemplateToXML(template)
	if err != nil {
		t.Fatalf("exportTemplateToXML returned error: %v", err)
	}

	assertContainsAll(t, xmlOutput, []string{
		`<header enabled="true" height="15">`,
		`style="header_style"`,
		"{{.CompanyName}}",
		`<line x1="15" y1="14"`,
		`color="#003366"`,
		`</header>`,
		`<footer enabled="true" height="10">`,
		"Page {{.PageNumber}}",
		`</footer>`,
	})
}

func TestExportSectionAttributes(t *testing.T) {
	template := newDefaultTemplateData()
	template.Sections = []TemplateSection{
		{
			ID:              "s1",
			Name:            "Overview",
			Condition:       "{{.Show}}",
			PaddingLeft:     6,
			PageBreakBefore: true,
			Elements: []TemplateElement{
				{ID: "t1", Type: "text", X: 10, Y: 10, Width: 80, Height: 10,
					Properties: map[string]interface{}{"content": "Hello"}},
			},
		},
		{
			ID:             "s2",
			Name:           "Items",
			Loop:           "{{.Items}}",
			LoopVariable:   "item",
			PageBreakAfter: true,
			Elements: []TemplateElement{
				{ID: "t2", Type: "text", X: 10, Y: 10, Width: 80, Height: 10,
					Properties: map[string]interface{}{"content": "{{.item.Name}}"}},
			},
		},
	}

	xmlOutput, err := exportTemplateToXML(template)
	if err != nil {
		t.Fatalf("exportTemplateToXML returned error: %v", err)
	}

	assertContainsAll(t, xmlOutput, []string{
		`section name="Overview" pageBreakBefore="true" condition="{{.Show}}" paddingLeft="6"`,
		`section name="Items" pageBreakAfter="true" loop="{{.Items}}" loopVariable="item"`,
	})
}

func TestExportMultiSectionValidInEngine(t *testing.T) {
	template := newDefaultTemplateData()
	template.Metadata = TemplateMetadata{
		Name:   "Multi-section Test",
		Author: "Test",
	}
	template.Fonts = []FontDefinition{
		{Name: "notosans", Family: "Noto Sans", Style: "", File: "fonts/NotoSans-Regular.ttf"},
	}
	template.Styles = []Style{
		{Name: "base", FontFamily: "Arial", FontSize: 10, TextColor: "#000000", Align: "L", LineHeight: 5},
		{Name: "accent", Extends: "base", TextColor: "#ff0000"},
	}
	template.Header = &TemplateStaticRegion{
		Enabled: true, Height: 12,
		Elements: []TemplateElement{
			{ID: "h1", Type: "text", X: 15, Y: 5, Width: 60, Height: 8,
				Properties: map[string]interface{}{"content": "Header", "style": "base"}},
		},
	}
	template.Footer = &TemplateStaticRegion{
		Enabled: true, Height: 10,
		Elements: []TemplateElement{
			{ID: "f1", Type: "text", X: 15, Y: 3, Width: 60, Height: 8,
				Properties: map[string]interface{}{"content": "Footer", "style": "base"}},
		},
	}
	template.Sections = []TemplateSection{
		{
			ID: "s1", Name: "Intro",
			Elements: []TemplateElement{
				{ID: "t1", Type: "text", X: 10, Y: 10, Width: 80, Height: 10,
					Properties: map[string]interface{}{"content": "Intro text", "style": "base", "wrap": true, "spacingAfter": 4}},
			},
		},
		{
			ID: "s2", Name: "Loop Section", Loop: "{{.Items}}", LoopVariable: "item", PaddingLeft: 4,
			Elements: []TemplateElement{
				{ID: "t2", Type: "text", X: 10, Y: 10, Width: 80, Height: 10,
					Properties: map[string]interface{}{"content": "{{.item.Name}}", "style": "accent"}},
			},
		},
	}

	xmlOutput, err := exportTemplateToXML(template)
	if err != nil {
		t.Fatalf("exportTemplateToXML returned error: %v", err)
	}

	engine := reportgo.New()
	if err := engine.LoadTemplateFromString(xmlOutput); err != nil {
		t.Fatalf("expected valid engine XML, got: %v\nXML:\n%s", err, xmlOutput)
	}
}

func TestExportSpacerElement(t *testing.T) {
	template := newDefaultTemplateData()
	template.Sections[0].Elements = append(template.Sections[0].Elements, TemplateElement{
		ID: "sp1", Type: "spacer", X: -1, Y: -1, Width: -1, Height: 15,
		Properties: map[string]interface{}{"height": 15.0},
	})

	xmlOutput, err := exportTemplateToXML(template)
	if err != nil {
		t.Fatalf("exportTemplateToXML returned error: %v", err)
	}

	assertContainsAll(t, xmlOutput, []string{
		`<spacer height="15"`,
	})

	engine := reportgo.New()
	if err := engine.LoadTemplateFromString(xmlOutput); err != nil {
		t.Fatalf("expected valid engine XML, got: %v\nXML:\n%s", err, xmlOutput)
	}
}

func TestExportPageBreakElement(t *testing.T) {
	template := newDefaultTemplateData()
	template.Sections[0].Elements = append(template.Sections[0].Elements, TemplateElement{
		ID: "pb1", Type: "pageBreak", X: -1, Y: -1, Width: -1, Height: 5,
		Properties: map[string]interface{}{"condition": "{{.NeedBreak}}"},
	})

	xmlOutput, err := exportTemplateToXML(template)
	if err != nil {
		t.Fatalf("exportTemplateToXML returned error: %v", err)
	}

	assertContainsAll(t, xmlOutput, []string{
		`<pageBreak condition="{{.NeedBreak}}"`,
	})

	engine := reportgo.New()
	if err := engine.LoadTemplateFromString(xmlOutput); err != nil {
		t.Fatalf("expected valid engine XML, got: %v\nXML:\n%s", err, xmlOutput)
	}
}

func TestExportRowElement(t *testing.T) {
	template := newDefaultTemplateData()
	template.Sections[0].Elements = append(template.Sections[0].Elements, TemplateElement{
		ID: "row1", Type: "row", X: -1, Y: -1, Width: -1, Height: -1,
		Properties: map[string]interface{}{
			"condition":    "{{.ShowRow}}",
			"spacingAfter": 5.0,
			"children": []interface{}{
				map[string]interface{}{
					"type": "text", "content": "Hello", "style": "base", "width": 40.0, "align": "L",
				},
				map[string]interface{}{
					"type": "image", "path": "logo.png", "width": 20.0, "height": 10.0,
				},
			},
		},
	})

	xmlOutput, err := exportTemplateToXML(template)
	if err != nil {
		t.Fatalf("exportTemplateToXML returned error: %v", err)
	}

	assertContainsAll(t, xmlOutput, []string{
		`<row condition="{{.ShowRow}}" spacingAfter="5"`,
		`<text`,
		`Hello`,
		`<image`,
		`path="logo.png"`,
		`</row>`,
	})

	engine := reportgo.New()
	if err := engine.LoadTemplateFromString(xmlOutput); err != nil {
		t.Fatalf("expected valid engine XML, got: %v\nXML:\n%s", err, xmlOutput)
	}
}

func TestExportRowGridElement(t *testing.T) {
	template := newDefaultTemplateData()
	template.Sections[0].Elements = append(template.Sections[0].Elements, TemplateElement{
		ID: "rg1", Type: "rowgrid", X: -1, Y: -1, Width: -1, Height: -1,
		Properties: map[string]interface{}{
			"condition":    "",
			"spacingAfter": 3.0,
			"columnCount":  3.0,
			"columns": []interface{}{
				map[string]interface{}{
					"elements": []interface{}{
						map[string]interface{}{
							"id": "c1t1", "type": "text", "x": -1.0, "y": -1.0,
							"width": -1.0, "height": -1.0,
							"properties": map[string]interface{}{
								"content": "Col1 Text", "style": "", "condition": "", "spacingAfter": 0.0,
							},
						},
					},
				},
				map[string]interface{}{
					"elements": []interface{}{
						map[string]interface{}{
							"id": "c2i1", "type": "image", "x": -1.0, "y": -1.0,
							"width": 20.0, "height": 10.0,
							"properties": map[string]interface{}{
								"path": "img.png", "condition": "", "spacingAfter": 0.0,
							},
						},
					},
				},
			},
		},
	})

	xmlOutput, err := exportTemplateToXML(template)
	if err != nil {
		t.Fatalf("exportTemplateToXML returned error: %v", err)
	}

	assertContainsAll(t, xmlOutput, []string{
		`<rowgrid`,
		`columns="3"`,
		`spacingAfter="3"`,
		`<col>`,
		`Col1 Text`,
		`img.png`,
		`</col>`,
		`</rowgrid>`,
	})

	engine := reportgo.New()
	if err := engine.LoadTemplateFromString(xmlOutput); err != nil {
		t.Fatalf("expected valid engine XML, got: %v\nXML:\n%s", err, xmlOutput)
	}
}

func TestExportRowRejectsInvalidChildren(t *testing.T) {
	template := newDefaultTemplateData()
	template.Sections[0].Elements = append(template.Sections[0].Elements, TemplateElement{
		ID: "row_bad", Type: "row", X: -1, Y: -1, Width: -1, Height: -1,
		Properties: map[string]interface{}{
			"children": []interface{}{
				map[string]interface{}{"type": "table"},
			},
		},
	})

	_, err := exportTemplateToXML(template)
	if err == nil {
		t.Fatal("expected error for invalid row child type, got nil")
	}
	if !strings.Contains(err.Error(), "row only supports text and image") {
		t.Fatalf("expected 'row only supports text and image' error, got: %v", err)
	}
}
