package main

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

type xmlReport struct {
	XMLName  xml.Name         `xml:"report"`
	XMLNS    string           `xml:"xmlns,attr"`
	Version  string           `xml:"version,attr,omitempty"`
	Metadata *xmlMetadata     `xml:"metadata,omitempty"`
	Document xmlDocument      `xml:"document"`
	Fonts    *xmlFonts        `xml:"fonts,omitempty"`
	Styles   *xmlStyles       `xml:"styles,omitempty"`
	Header   *xmlStaticRegion `xml:"header,omitempty"`
	Footer   *xmlStaticRegion `xml:"footer,omitempty"`
	Sections xmlSections      `xml:"sections"`
}

type xmlMetadata struct {
	Name        string `xml:"name,omitempty"`
	Description string `xml:"description,omitempty"`
	Author      string `xml:"author,omitempty"`
	Created     string `xml:"created,omitempty"`
	Modified    string `xml:"modified,omitempty"`
}

type xmlDocument struct {
	Orientation string         `xml:"orientation,attr,omitempty"`
	Unit        string         `xml:"unit,attr,omitempty"`
	Format      string         `xml:"format,attr,omitempty"`
	Margins     *xmlMargins    `xml:"margins,omitempty"`
	CustomSize  *xmlCustomSize `xml:"customSize,omitempty"`
}

type xmlMargins struct {
	Top    float64 `xml:"top,attr,omitempty"`
	Right  float64 `xml:"right,attr,omitempty"`
	Bottom float64 `xml:"bottom,attr,omitempty"`
	Left   float64 `xml:"left,attr,omitempty"`
}

type xmlCustomSize struct {
	Width  float64 `xml:"width,attr,omitempty"`
	Height float64 `xml:"height,attr,omitempty"`
}

type xmlFonts struct {
	Fonts []xmlFont `xml:"font"`
}

type xmlFont struct {
	Name   string `xml:"name,attr,omitempty"`
	Family string `xml:"family,attr,omitempty"`
	Style  string `xml:"style,attr,omitempty"`
	File   string `xml:"file,attr,omitempty"`
}

type xmlStyles struct {
	Styles []xmlStyle `xml:"style"`
}

type xmlStyle struct {
	Name       string       `xml:"name,attr,omitempty"`
	Extends    string       `xml:"extends,attr,omitempty"`
	FontFamily string       `xml:"fontFamily,omitempty"`
	FontStyle  string       `xml:"fontStyle,omitempty"`
	FontSize   int          `xml:"fontSize,omitempty"`
	TextColor  *xmlRGBColor `xml:"textColor,omitempty"`
	FillColor  *xmlRGBColor `xml:"fillColor,omitempty"`
	Align      string       `xml:"align,omitempty"`
	LineHeight float64      `xml:"lineHeight,omitempty"`
}

type xmlStaticRegion struct {
	Enabled  bool    `xml:"enabled,attr,omitempty"`
	Height   float64 `xml:"height,attr,omitempty"`
	Elements []any   `xml:"-"`
}

type xmlSections struct {
	Sections []xmlSection `xml:"section"`
}

type xmlSection struct {
	Name            string  `xml:"name,attr,omitempty"`
	PageBreakBefore bool    `xml:"pageBreakBefore,attr,omitempty"`
	PageBreakAfter  bool    `xml:"pageBreakAfter,attr,omitempty"`
	Condition       string  `xml:"condition,attr,omitempty"`
	Loop            string  `xml:"loop,attr,omitempty"`
	LoopVariable    string  `xml:"loopVariable,attr,omitempty"`
	PaddingLeft     float64 `xml:"paddingLeft,attr,omitempty"`
	Elements        []any   `xml:"-"`
}

type xmlText struct {
	XMLName      xml.Name `xml:"text"`
	Condition    string   `xml:"condition,attr,omitempty"`
	SpacingAfter float64  `xml:"spacingAfter,attr,omitempty"`
	Style        string   `xml:"style,attr,omitempty"`
	X            *float64 `xml:"x,attr,omitempty"`
	Y            *float64 `xml:"y,attr,omitempty"`
	Width        *float64 `xml:"width,attr,omitempty"`
	Align        string   `xml:"align,attr,omitempty"`
	Wrap         bool     `xml:"wrap,attr,omitempty"`
	Content      string   `xml:",chardata"`
}

type xmlImage struct {
	XMLName      xml.Name `xml:"image"`
	Condition    string   `xml:"condition,attr,omitempty"`
	SpacingAfter float64  `xml:"spacingAfter,attr,omitempty"`
	Path         string   `xml:"path,attr,omitempty"`
	X            *float64 `xml:"x,attr,omitempty"`
	Y            *float64 `xml:"y,attr,omitempty"`
	Width        *float64 `xml:"width,attr,omitempty"`
	Height       *float64 `xml:"height,attr,omitempty"`
	Align        string   `xml:"align,attr,omitempty"`
}

type xmlTable struct {
	XMLName           xml.Name     `xml:"table"`
	Condition         string       `xml:"condition,attr,omitempty"`
	SpacingAfter      float64      `xml:"spacingAfter,attr,omitempty"`
	DataSource        string       `xml:"dataSource,attr,omitempty"`
	HeaderStyle       string       `xml:"headerStyle,attr,omitempty"`
	CellStyle         string       `xml:"cellStyle,attr,omitempty"`
	Border            bool         `xml:"border,attr,omitempty"`
	AlternateRowColor *xmlRGBColor `xml:"alternateRowColor,omitempty"`
	Columns           xmlColumns   `xml:"columns"`
}

type xmlColumns struct {
	Columns []xmlColumn `xml:"column"`
}

type xmlColumn struct {
	Header string   `xml:"header,attr,omitempty"`
	Field  string   `xml:"field,attr,omitempty"`
	Width  *float64 `xml:"width,attr,omitempty"`
	Align  string   `xml:"align,attr,omitempty"`
	Format string   `xml:"format,attr,omitempty"`
}

type xmlList struct {
	XMLName      xml.Name `xml:"list"`
	Condition    string   `xml:"condition,attr,omitempty"`
	SpacingAfter float64  `xml:"spacingAfter,attr,omitempty"`
	Items        string   `xml:"items,attr,omitempty"`
	Style        string   `xml:"style,attr,omitempty"`
	Bullet       string   `xml:"bullet,attr,omitempty"`
	Indent       float64  `xml:"indent,attr,omitempty"`
}

type xmlKeyValueList struct {
	XMLName      xml.Name          `xml:"keyValueList"`
	Condition    string            `xml:"condition,attr,omitempty"`
	SpacingAfter float64           `xml:"spacingAfter,attr,omitempty"`
	Style        string            `xml:"style,attr,omitempty"`
	KeyWidth     float64           `xml:"keyWidth,attr,omitempty"`
	ValueWidth   float64           `xml:"valueWidth,attr,omitempty"`
	ValueAlign   string            `xml:"valueAlign,attr,omitempty"`
	Items        []xmlKeyValueItem `xml:"item,omitempty"`
}

type xmlKeyValueItem struct {
	Key   string `xml:"key,attr,omitempty"`
	Value string `xml:"value,attr,omitempty"`
}

type xmlLine struct {
	XMLName      xml.Name `xml:"line"`
	Condition    string   `xml:"condition,attr,omitempty"`
	SpacingAfter float64  `xml:"spacingAfter,attr,omitempty"`
	X1           *float64 `xml:"x1,attr,omitempty"`
	Y1           *float64 `xml:"y1,attr,omitempty"`
	X2           *float64 `xml:"x2,attr,omitempty"`
	Y2           *float64 `xml:"y2,attr,omitempty"`
	Color        string   `xml:"color,attr,omitempty"`
	Width        float64  `xml:"width,attr,omitempty"`
}

type xmlRectangle struct {
	XMLName      xml.Name     `xml:"rectangle"`
	Condition    string       `xml:"condition,attr,omitempty"`
	SpacingAfter float64      `xml:"spacingAfter,attr,omitempty"`
	X            *float64     `xml:"x,attr,omitempty"`
	Y            *float64     `xml:"y,attr,omitempty"`
	Width        *float64     `xml:"width,attr,omitempty"`
	Height       *float64     `xml:"height,attr,omitempty"`
	Radius       float64      `xml:"radius,omitempty"`
	FillColor    *xmlRGBColor `xml:"fillColor,omitempty"`
	BorderColor  *xmlRGBColor `xml:"borderColor,omitempty"`
	BorderWidth  float64      `xml:"borderWidth,omitempty"`
}

type xmlRow struct {
	XMLName      xml.Name `xml:"row"`
	Condition    string   `xml:"condition,attr,omitempty"`
	SpacingAfter float64  `xml:"spacingAfter,attr,omitempty"`
	Elements     []any    `xml:"-"`
}

type xmlRowGrid struct {
	XMLName      xml.Name        `xml:"rowgrid"`
	Condition    string          `xml:"condition,attr,omitempty"`
	SpacingAfter float64         `xml:"spacingAfter,attr,omitempty"`
	Columns      int             `xml:"columns,attr,omitempty"`
	Cols         []xmlRowGridCol `xml:"-"`
}

type xmlRowGridCol struct {
	XMLName  xml.Name `xml:"col"`
	Elements []any    `xml:"-"`
}

type xmlSpacer struct {
	XMLName xml.Name `xml:"spacer"`
	Height  float64  `xml:"height,attr,omitempty"`
}

type xmlPageBreak struct {
	XMLName   xml.Name `xml:"pageBreak"`
	Condition string   `xml:"condition,attr,omitempty"`
}

type xmlRGBColor struct {
	R int `xml:"r,attr,omitempty"`
	G int `xml:"g,attr,omitempty"`
	B int `xml:"b,attr,omitempty"`
}

func exportTemplateToXML(template *TemplateData) (string, error) {
	template = normalizeTemplateData(template)
	report, err := buildXMLReport(template)
	if err != nil {
		return "", err
	}

	data, err := xml.MarshalIndent(report, "", "    ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal template XML: %w", err)
	}

	return xml.Header + string(data), nil
}

func buildXMLReport(template *TemplateData) (*xmlReport, error) {
	report := &xmlReport{
		XMLNS:   "http://reportgo.io/schema/v1",
		Version: template.Version,
		Metadata: &xmlMetadata{
			Name:        template.Metadata.Name,
			Description: template.Metadata.Description,
			Author:      template.Metadata.Author,
			Created:     template.Metadata.Created,
			Modified:    template.Metadata.Modified,
		},
		Document: xmlDocument{
			Orientation: template.Document.Orientation,
			Unit:        template.Document.Unit,
			Format:      template.Document.Format,
			Margins: &xmlMargins{
				Top:    template.Document.Margins.Top,
				Right:  template.Document.Margins.Right,
				Bottom: template.Document.Margins.Bottom,
				Left:   template.Document.Margins.Left,
			},
		},
	}

	if template.Document.CustomSize != nil {
		report.Document.CustomSize = &xmlCustomSize{
			Width:  template.Document.CustomSize.Width,
			Height: template.Document.CustomSize.Height,
		}
	}
	if isEmptyMetadata(report.Metadata) {
		report.Metadata = nil
	}
	if len(template.Fonts) > 0 {
		fonts := make([]xmlFont, 0, len(template.Fonts))
		for _, font := range template.Fonts {
			fonts = append(fonts, xmlFont{Name: font.Name, Family: font.Family, Style: font.Style, File: font.File})
		}
		report.Fonts = &xmlFonts{Fonts: fonts}
	}
	if len(template.Styles) > 0 {
		styles := make([]xmlStyle, 0, len(template.Styles))
		for _, style := range template.Styles {
			styles = append(styles, xmlStyle{
				Name:       style.Name,
				Extends:    style.Extends,
				FontFamily: style.FontFamily,
				FontStyle:  style.FontStyle,
				FontSize:   style.FontSize,
				TextColor:  parseHexColor(style.TextColor),
				FillColor:  parseHexColor(style.FillColor),
				Align:      style.Align,
				LineHeight: style.LineHeight,
			})
		}
		report.Styles = &xmlStyles{Styles: styles}
	}
	if template.Header != nil {
		region, err := buildXMLStaticRegion(*template.Header)
		if err != nil {
			return nil, err
		}
		report.Header = region
	}
	if template.Footer != nil {
		region, err := buildXMLStaticRegion(*template.Footer)
		if err != nil {
			return nil, err
		}
		report.Footer = region
	}

	sections := make([]xmlSection, 0, len(template.Sections))
	for _, section := range template.Sections {
		elements, err := buildXMLElements(section.Elements, false)
		if err != nil {
			return nil, fmt.Errorf("section %q: %w", section.Name, err)
		}
		sections = append(sections, xmlSection{
			Name:            section.Name,
			PageBreakBefore: section.PageBreakBefore,
			PageBreakAfter:  section.PageBreakAfter,
			Condition:       section.Condition,
			Loop:            section.Loop,
			LoopVariable:    section.LoopVariable,
			PaddingLeft:     section.PaddingLeft,
			Elements:        elements,
		})
	}
	report.Sections = xmlSections{Sections: sections}

	return report, nil
}

func buildXMLStaticRegion(region TemplateStaticRegion) (*xmlStaticRegion, error) {
	elements, err := buildXMLElements(region.Elements, true)
	if err != nil {
		return nil, err
	}

	return &xmlStaticRegion{
		Enabled:  region.Enabled,
		Height:   region.Height,
		Elements: elements,
	}, nil
}

func buildXMLElements(elements []TemplateElement, regionOnly bool) ([]any, error) {
	xmlElements := make([]any, 0, len(elements))
	for _, element := range elements {
		xmlElement, err := buildXMLElement(element, regionOnly)
		if err != nil {
			return nil, fmt.Errorf("element %q (%s): %w", element.ID, element.Type, err)
		}
		if xmlElement != nil {
			xmlElements = append(xmlElements, xmlElement)
		}
	}
	return xmlElements, nil
}

func buildXMLElement(element TemplateElement, regionOnly bool) (any, error) {
	props := element.Properties
	if props == nil {
		props = map[string]interface{}{}
	}

	switch element.Type {
	case "text":
		return xmlText{
			Condition:    stringProp(props, "condition"),
			SpacingAfter: floatProp(props, "spacingAfter"),
			Style:        stringProp(props, "style"),
			X:            optionalFloat(element.X),
			Y:            optionalFloat(element.Y),
			Width:        optionalFloat(element.Width),
			Align:        stringProp(props, "align"),
			Wrap:         boolProp(props, "wrap"),
			Content:      stringProp(props, "content"),
		}, nil
	case "image":
		return xmlImage{
			Condition:    stringProp(props, "condition"),
			SpacingAfter: floatProp(props, "spacingAfter"),
			Path:         stringProp(props, "path"),
			X:            optionalFloat(element.X),
			Y:            optionalFloat(element.Y),
			Width:        optionalFloat(element.Width),
			Height:       optionalFloat(element.Height),
			Align:        stringProp(props, "align"),
		}, nil
	case "table":
		columns, err := buildXMLColumns(anySliceProp(props, "columns"))
		if err != nil {
			return nil, err
		}
		return xmlTable{
			Condition:         stringProp(props, "condition"),
			SpacingAfter:      floatProp(props, "spacingAfter"),
			DataSource:        defaultString(stringProp(props, "dataSource"), "{{.Data}}"),
			HeaderStyle:       stringProp(props, "headerStyle"),
			CellStyle:         stringProp(props, "cellStyle"),
			Border:            boolProp(props, "border"),
			AlternateRowColor: colorProp(props, "alternateRowColor"),
			Columns:           xmlColumns{Columns: columns},
		}, nil
	case "list":
		if regionOnly {
			return nil, fmt.Errorf("list is not supported in header/footer")
		}
		return xmlList{
			Condition:    stringProp(props, "condition"),
			SpacingAfter: floatProp(props, "spacingAfter"),
			Items:        stringProp(props, "items"),
			Style:        stringProp(props, "style"),
			Bullet:       stringProp(props, "bullet"),
			Indent:       floatProp(props, "indent"),
		}, nil
	case "keyValueList":
		if regionOnly {
			return nil, fmt.Errorf("keyValueList is not supported in header/footer")
		}
		items, err := buildXMLKeyValueItems(anySliceProp(props, "items"), stringProp(props, "dataSource"))
		if err != nil {
			return nil, err
		}
		return xmlKeyValueList{
			Condition:    stringProp(props, "condition"),
			SpacingAfter: floatProp(props, "spacingAfter"),
			Style:        stringProp(props, "style"),
			KeyWidth:     floatProp(props, "keyWidth"),
			ValueWidth:   floatProp(props, "valueWidth"),
			ValueAlign:   stringProp(props, "valueAlign"),
			Items:        items,
		}, nil
	case "rectangle":
		if regionOnly {
			return nil, fmt.Errorf("rectangle is not supported in header/footer")
		}
		return xmlRectangle{
			Condition:    stringProp(props, "condition"),
			SpacingAfter: floatProp(props, "spacingAfter"),
			X:            optionalFloat(element.X),
			Y:            optionalFloat(element.Y),
			Width:        optionalFloat(element.Width),
			Height:       optionalFloat(element.Height),
			Radius:       floatProp(props, "radius"),
			FillColor:    colorProp(props, "fillColor"),
			BorderColor:  colorProp(props, "borderColor"),
			BorderWidth:  floatProp(props, "borderWidth"),
		}, nil
	case "line":
		x1 := optionalFloat(element.X)
		y1 := optionalFloat(element.Y)
		x2 := optionalFloat(sumIfPresent(element.X, element.Width))
		y2 := optionalFloat(element.Y)
		return xmlLine{
			Condition:    stringProp(props, "condition"),
			SpacingAfter: floatProp(props, "spacingAfter"),
			X1:           x1,
			Y1:           y1,
			X2:           x2,
			Y2:           y2,
			Color:        defaultString(stringProp(props, "color"), "#000000"),
			Width:        defaultFloat(floatProp(props, "thickness"), 1),
		}, nil
	case "row":
		if regionOnly {
			return nil, fmt.Errorf("row is not supported in header/footer")
		}
		children, err := buildXMLRowChildren(anySliceProp(props, "children"))
		if err != nil {
			return nil, err
		}
		return xmlRow{
			Condition:    stringProp(props, "condition"),
			SpacingAfter: floatProp(props, "spacingAfter"),
			Elements:     children,
		}, nil
	case "rowgrid":
		if regionOnly {
			return nil, fmt.Errorf("rowgrid is not supported in header/footer")
		}
		cols, err := buildXMLRowGridCols(anySliceProp(props, "columns"))
		if err != nil {
			return nil, err
		}
		return xmlRowGrid{
			Condition:    stringProp(props, "condition"),
			SpacingAfter: floatProp(props, "spacingAfter"),
			Columns:      int(floatProp(props, "columnCount")),
			Cols:         cols,
		}, nil
	case "spacer":
		return xmlSpacer{
			Height: floatProp(props, "height"),
		}, nil
	case "pageBreak":
		if regionOnly {
			return nil, fmt.Errorf("pageBreak is not supported in header/footer")
		}
		return xmlPageBreak{
			Condition: stringProp(props, "condition"),
		}, nil
	default:
		return nil, fmt.Errorf("unsupported element type")
	}
}

func buildXMLColumns(columns []interface{}) ([]xmlColumn, error) {
	if len(columns) == 0 {
		return []xmlColumn{{Header: "Column 1", Field: "col1", Width: floatPtr(60), Align: "L"}}, nil
	}

	xmlColumns := make([]xmlColumn, 0, len(columns))
	for _, column := range columns {
		colMap, ok := column.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid table column shape")
		}
		width := floatProp(colMap, "width")
		xmlColumns = append(xmlColumns, xmlColumn{
			Header: stringProp(colMap, "header"),
			Field:  stringProp(colMap, "field"),
			Width:  optionalFloat(width),
			Align:  defaultString(stringProp(colMap, "align"), "L"),
			Format: stringProp(colMap, "format"),
		})
	}

	return xmlColumns, nil
}

func buildXMLKeyValueItems(items []interface{}, legacyDataSource string) ([]xmlKeyValueItem, error) {
	if len(items) == 0 {
		if legacyDataSource != "" {
			return nil, fmt.Errorf("legacy keyValueList dataSource export is no longer supported; convert to explicit items first")
		}
		return []xmlKeyValueItem{}, nil
	}

	xmlItems := make([]xmlKeyValueItem, 0, len(items))
	for _, item := range items {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid keyValueList item shape")
		}
		xmlItems = append(xmlItems, xmlKeyValueItem{
			Key:   stringProp(itemMap, "key"),
			Value: stringProp(itemMap, "value"),
		})
	}

	return xmlItems, nil
}

func buildXMLRowChildren(children []interface{}) ([]any, error) {
	result := make([]any, 0, len(children))
	for _, child := range children {
		childMap, ok := child.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid row child element shape")
		}
		childType := stringProp(childMap, "type")
		childProps := childMap
		switch childType {
		case "text":
			result = append(result, xmlText{
				Condition:    stringProp(childProps, "condition"),
				SpacingAfter: floatProp(childProps, "spacingAfter"),
				Style:        stringProp(childProps, "style"),
				Width:        optionalFloat(floatProp(childProps, "width")),
				Align:        stringProp(childProps, "align"),
				Wrap:         boolProp(childProps, "wrap"),
				Content:      stringProp(childProps, "content"),
			})
		case "image":
			result = append(result, xmlImage{
				Condition:    stringProp(childProps, "condition"),
				SpacingAfter: floatProp(childProps, "spacingAfter"),
				Path:         stringProp(childProps, "path"),
				Width:        optionalFloat(floatProp(childProps, "width")),
				Height:       optionalFloat(floatProp(childProps, "height")),
				Align:        stringProp(childProps, "align"),
			})
		default:
			return nil, fmt.Errorf("row only supports text and image children, got %q", childType)
		}
	}
	return result, nil
}

func buildXMLRowGridCols(columns []interface{}) ([]xmlRowGridCol, error) {
	result := make([]xmlRowGridCol, 0, len(columns))
	for _, col := range columns {
		colMap, ok := col.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid rowgrid column shape")
		}
		colElements := anySliceProp(colMap, "elements")
		xmlElements, err := buildXMLElements(convertSliceOfMapsToTemplateElements(colElements), false)
		if err != nil {
			return nil, fmt.Errorf("rowgrid col: %w", err)
		}
		result = append(result, xmlRowGridCol{Elements: xmlElements})
	}
	return result, nil
}

func convertSliceOfMapsToTemplateElements(items []interface{}) []TemplateElement {
	result := make([]TemplateElement, 0, len(items))
	for _, item := range items {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		elem := TemplateElement{
			ID:     stringProp(itemMap, "id"),
			Type:   stringProp(itemMap, "type"),
			X:      defaultFloat(floatProp(itemMap, "x"), -1),
			Y:      defaultFloat(floatProp(itemMap, "y"), -1),
			Width:  defaultFloat(floatProp(itemMap, "width"), -1),
			Height: defaultFloat(floatProp(itemMap, "height"), -1),
		}
		if propsRaw, ok := itemMap["properties"]; ok {
			if propsMap, ok := propsRaw.(map[string]interface{}); ok {
				elem.Properties = propsMap
			}
		}
		result = append(result, elem)
	}
	return result
}

func (s xmlSection) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = "section"
	start.Attr = append(start.Attr,
		optionalAttr("name", s.Name),
		optionalBoolAttr("pageBreakBefore", s.PageBreakBefore),
		optionalBoolAttr("pageBreakAfter", s.PageBreakAfter),
		optionalAttr("condition", s.Condition),
		optionalAttr("loop", s.Loop),
		optionalAttr("loopVariable", s.LoopVariable),
		optionalFloatAttr("paddingLeft", s.PaddingLeft),
	)
	if err := e.EncodeToken(xml.StartElement{Name: xml.Name{Local: "section"}, Attr: compactAttrs(start.Attr)}); err != nil {
		return err
	}
	for _, element := range s.Elements {
		if err := e.Encode(element); err != nil {
			return err
		}
	}
	if err := e.EncodeToken(xml.EndElement{Name: xml.Name{Local: "section"}}); err != nil {
		return err
	}
	return e.Flush()
}

func (r xmlStaticRegion) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Attr = compactAttrs([]xml.Attr{
		optionalBoolAttr("enabled", r.Enabled),
		optionalFloatAttr("height", r.Height),
	})
	if err := e.EncodeToken(start); err != nil {
		return err
	}
	for _, element := range r.Elements {
		if err := e.Encode(element); err != nil {
			return err
		}
	}
	if err := e.EncodeToken(xml.EndElement{Name: start.Name}); err != nil {
		return err
	}
	return e.Flush()
}

func (r xmlRow) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = "row"
	start.Attr = compactAttrs([]xml.Attr{
		optionalAttr("condition", r.Condition),
		optionalFloatAttr("spacingAfter", r.SpacingAfter),
	})
	if err := e.EncodeToken(start); err != nil {
		return err
	}
	for _, element := range r.Elements {
		if err := e.Encode(element); err != nil {
			return err
		}
	}
	if err := e.EncodeToken(xml.EndElement{Name: start.Name}); err != nil {
		return err
	}
	return e.Flush()
}

func (r xmlRowGrid) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = "rowgrid"
	start.Attr = compactAttrs([]xml.Attr{
		optionalAttr("condition", r.Condition),
		optionalFloatAttr("spacingAfter", r.SpacingAfter),
		optionalAttr("columns", strconv.Itoa(r.Columns)),
	})
	if err := e.EncodeToken(start); err != nil {
		return err
	}
	for _, col := range r.Cols {
		if err := e.Encode(col); err != nil {
			return err
		}
	}
	if err := e.EncodeToken(xml.EndElement{Name: start.Name}); err != nil {
		return err
	}
	return e.Flush()
}

func (c xmlRowGridCol) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = "col"
	start.Attr = nil
	if err := e.EncodeToken(start); err != nil {
		return err
	}
	for _, element := range c.Elements {
		if err := e.Encode(element); err != nil {
			return err
		}
	}
	if err := e.EncodeToken(xml.EndElement{Name: start.Name}); err != nil {
		return err
	}
	return e.Flush()
}

func isEmptyMetadata(metadata *xmlMetadata) bool {
	return metadata == nil || (metadata.Name == "" && metadata.Description == "" && metadata.Author == "" && metadata.Created == "" && metadata.Modified == "")
}

func parseHexColor(value string) *xmlRGBColor {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	if strings.HasPrefix(value, "#") && len(value) == 7 {
		r, errR := strconv.ParseInt(value[1:3], 16, 64)
		g, errG := strconv.ParseInt(value[3:5], 16, 64)
		b, errB := strconv.ParseInt(value[5:7], 16, 64)
		if errR == nil && errG == nil && errB == nil {
			return &xmlRGBColor{R: int(r), G: int(g), B: int(b)}
		}
	}
	return nil
}

func colorProp(props map[string]interface{}, key string) *xmlRGBColor {
	value, ok := props[key]
	if !ok || value == nil {
		return nil
	}
	switch typed := value.(type) {
	case string:
		return parseHexColor(typed)
	case map[string]interface{}:
		return &xmlRGBColor{
			R: int(floatProp(typed, "r")),
			G: int(floatProp(typed, "g")),
			B: int(floatProp(typed, "b")),
		}
	default:
		return nil
	}
}

func stringProp(props map[string]interface{}, key string) string {
	value, ok := props[key]
	if !ok || value == nil {
		return ""
	}
	stringValue, ok := value.(string)
	if ok {
		return stringValue
	}
	return fmt.Sprint(value)
}

func floatProp(props map[string]interface{}, key string) float64 {
	value, ok := props[key]
	if !ok || value == nil {
		return 0
	}
	switch typed := value.(type) {
	case float64:
		return typed
	case float32:
		return float64(typed)
	case int:
		return float64(typed)
	case int64:
		return float64(typed)
	case string:
		parsed, _ := strconv.ParseFloat(typed, 64)
		return parsed
	default:
		return 0
	}
}

func boolProp(props map[string]interface{}, key string) bool {
	value, ok := props[key]
	if !ok || value == nil {
		return false
	}
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		return strings.EqualFold(typed, "true")
	default:
		return false
	}
}

func anySliceProp(props map[string]interface{}, key string) []interface{} {
	value, ok := props[key]
	if !ok || value == nil {
		return nil
	}
	if typed, ok := value.([]interface{}); ok {
		return typed
	}
	return nil
}

func optionalFloat(value float64) *float64 {
	if value < 0 {
		return nil
	}
	return floatPtr(value)
}

func floatPtr(value float64) *float64 {
	return &value
}

func sumIfPresent(left, right float64) float64 {
	if left < 0 || right < 0 {
		return -1
	}
	return left + right
}

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func defaultFloat(value, fallback float64) float64 {
	if value == 0 {
		return fallback
	}
	return value
}

func optionalAttr(name, value string) xml.Attr {
	return xml.Attr{Name: xml.Name{Local: name}, Value: value}
}

func optionalBoolAttr(name string, value bool) xml.Attr {
	if !value {
		return xml.Attr{}
	}
	return xml.Attr{Name: xml.Name{Local: name}, Value: "true"}
}

func optionalFloatAttr(name string, value float64) xml.Attr {
	if value == 0 {
		return xml.Attr{}
	}
	return xml.Attr{Name: xml.Name{Local: name}, Value: strconv.FormatFloat(value, 'f', -1, 64)}
}

func compactAttrs(attrs []xml.Attr) []xml.Attr {
	compact := make([]xml.Attr, 0, len(attrs))
	for _, attr := range attrs {
		if attr.Name.Local == "" {
			continue
		}
		if attr.Value == "" && attr.Name.Local != "name" {
			continue
		}
		compact = append(compact, attr)
	}
	return compact
}
