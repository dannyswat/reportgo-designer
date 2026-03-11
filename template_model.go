package main

import "encoding/json"

// TemplateData is the canonical designer document model.
type TemplateData struct {
	Version  string                `json:"version"`
	Metadata TemplateMetadata      `json:"metadata"`
	Document TemplateDocument      `json:"document"`
	Fonts    []FontDefinition      `json:"fonts,omitempty"`
	Styles   []Style               `json:"styles"`
	Header   *TemplateStaticRegion `json:"header,omitempty"`
	Footer   *TemplateStaticRegion `json:"footer,omitempty"`
	Sections []TemplateSection     `json:"sections"`
}

type TemplateMetadata struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Author      string `json:"author,omitempty"`
	Created     string `json:"created,omitempty"`
	Modified    string `json:"modified,omitempty"`
}

type TemplateDocument struct {
	Orientation string              `json:"orientation"`
	Unit        string              `json:"unit"`
	Format      string              `json:"format"`
	Margins     TemplateMargins     `json:"margins"`
	CustomSize  *TemplateCustomSize `json:"customSize,omitempty"`
}

type TemplateMargins struct {
	Top    float64 `json:"top"`
	Right  float64 `json:"right"`
	Bottom float64 `json:"bottom"`
	Left   float64 `json:"left"`
}

type TemplateCustomSize struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type FontDefinition struct {
	Name   string `json:"name,omitempty"`
	Family string `json:"family"`
	Style  string `json:"style,omitempty"`
	File   string `json:"file"`
}

type TemplateStaticRegion struct {
	Enabled  bool              `json:"enabled"`
	Height   float64           `json:"height"`
	Elements []TemplateElement `json:"elements"`
}

// TemplateElement represents a single element in the template.
type TemplateElement struct {
	ID         string                 `json:"id"`
	Type       string                 `json:"type"`
	X          float64                `json:"x"`
	Y          float64                `json:"y"`
	Width      float64                `json:"width"`
	Height     float64                `json:"height"`
	Properties map[string]interface{} `json:"properties"`
}

// TemplateSection represents a section in the template.
type TemplateSection struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	PageBreakBefore bool              `json:"pageBreakBefore,omitempty"`
	PageBreakAfter  bool              `json:"pageBreakAfter,omitempty"`
	Condition       string            `json:"condition,omitempty"`
	Loop            string            `json:"loop,omitempty"`
	LoopVariable    string            `json:"loopVariable,omitempty"`
	PaddingLeft     float64           `json:"paddingLeft,omitempty"`
	Elements        []TemplateElement `json:"elements"`
}

// Style defines a reusable text style.
type Style struct {
	Name       string  `json:"name"`
	Extends    string  `json:"extends,omitempty"`
	FontFamily string  `json:"fontFamily,omitempty"`
	FontSize   int     `json:"fontSize,omitempty"`
	FontStyle  string  `json:"fontStyle,omitempty"`
	TextColor  string  `json:"textColor,omitempty"`
	FillColor  string  `json:"fillColor,omitempty"`
	Align      string  `json:"align,omitempty"`
	LineHeight float64 `json:"lineHeight,omitempty"`
}

type legacyTemplateData struct {
	Name        string             `json:"name"`
	Description string             `json:"description"`
	PageSize    string             `json:"pageSize"`
	Orientation string             `json:"orientation"`
	Margins     map[string]float64 `json:"margins"`
	Sections    []TemplateSection  `json:"sections"`
	Styles      []Style            `json:"styles"`
}

func newDefaultTemplateData() *TemplateData {
	return normalizeTemplateData(&TemplateData{
		Version: "1.0",
		Metadata: TemplateMetadata{
			Name: "Untitled Report",
		},
		Document: TemplateDocument{
			Orientation: "portrait",
			Unit:        "mm",
			Format:      "A4",
			Margins: TemplateMargins{
				Top:    15,
				Right:  15,
				Bottom: 15,
				Left:   15,
			},
		},
		Sections: []TemplateSection{{
			ID:       "section_1",
			Name:     "Main Section",
			Elements: []TemplateElement{},
		}},
		Styles: defaultStyles(),
	})
}

func defaultStyles() []Style {
	return []Style{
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
	}
}

func parseTemplateDataJSON(data []byte) (*TemplateData, error) {
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(data, &envelope); err != nil {
		return nil, err
	}

	if _, ok := envelope["metadata"]; ok {
		var template TemplateData
		if err := json.Unmarshal(data, &template); err != nil {
			return nil, err
		}
		return normalizeTemplateData(&template), nil
	}

	var legacy legacyTemplateData
	if err := json.Unmarshal(data, &legacy); err != nil {
		return nil, err
	}

	template := &TemplateData{
		Version: "1.0",
		Metadata: TemplateMetadata{
			Name:        legacy.Name,
			Description: legacy.Description,
		},
		Document: TemplateDocument{
			Orientation: legacy.Orientation,
			Unit:        "mm",
			Format:      legacy.PageSize,
			Margins: TemplateMargins{
				Top:    legacy.Margins["top"],
				Right:  legacy.Margins["right"],
				Bottom: legacy.Margins["bottom"],
				Left:   legacy.Margins["left"],
			},
		},
		Sections: legacy.Sections,
		Styles:   legacy.Styles,
	}

	return normalizeTemplateData(template), nil
}

func normalizeTemplateData(template *TemplateData) *TemplateData {
	if template == nil {
		return newDefaultTemplateData()
	}

	if template.Version == "" {
		template.Version = "1.0"
	}
	if template.Metadata.Name == "" {
		template.Metadata.Name = "Untitled Report"
	}
	if template.Document.Orientation == "" {
		template.Document.Orientation = "portrait"
	}
	if template.Document.Unit == "" {
		template.Document.Unit = "mm"
	}
	if template.Document.Format == "" {
		template.Document.Format = "A4"
	}
	if template.Document.Margins.Top == 0 {
		template.Document.Margins.Top = 15
	}
	if template.Document.Margins.Right == 0 {
		template.Document.Margins.Right = 15
	}
	if template.Document.Margins.Bottom == 0 {
		template.Document.Margins.Bottom = 15
	}
	if template.Document.Margins.Left == 0 {
		template.Document.Margins.Left = 15
	}
	if len(template.Sections) == 0 {
		template.Sections = []TemplateSection{{
			ID:       "section_1",
			Name:     "Main Section",
			Elements: []TemplateElement{},
		}}
	}
	for sectionIndex := range template.Sections {
		if template.Sections[sectionIndex].ID == "" {
			template.Sections[sectionIndex].ID = "section"
		}
		if template.Sections[sectionIndex].Name == "" {
			template.Sections[sectionIndex].Name = "Section"
		}
		if template.Sections[sectionIndex].Elements == nil {
			template.Sections[sectionIndex].Elements = []TemplateElement{}
		}
		for elementIndex := range template.Sections[sectionIndex].Elements {
			if template.Sections[sectionIndex].Elements[elementIndex].Properties == nil {
				template.Sections[sectionIndex].Elements[elementIndex].Properties = map[string]interface{}{}
			}
		}
	}
	if template.Styles == nil {
		template.Styles = defaultStyles()
	}
	if template.Fonts == nil {
		template.Fonts = []FontDefinition{}
	}
	if template.Header != nil && template.Header.Elements == nil {
		template.Header.Elements = []TemplateElement{}
	}
	if template.Footer != nil && template.Footer.Elements == nil {
		template.Footer.Elements = []TemplateElement{}
	}

	return template
}
