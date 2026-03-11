export namespace main {
	
	export class FontDefinition {
	    name?: string;
	    family: string;
	    style?: string;
	    file: string;
	
	    static createFrom(source: any = {}) {
	        return new FontDefinition(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.family = source["family"];
	        this.style = source["style"];
	        this.file = source["file"];
	    }
	}
	export class Style {
	    name: string;
	    extends?: string;
	    fontFamily?: string;
	    fontSize?: number;
	    fontStyle?: string;
	    textColor?: string;
	    fillColor?: string;
	    align?: string;
	    lineHeight?: number;
	
	    static createFrom(source: any = {}) {
	        return new Style(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.extends = source["extends"];
	        this.fontFamily = source["fontFamily"];
	        this.fontSize = source["fontSize"];
	        this.fontStyle = source["fontStyle"];
	        this.textColor = source["textColor"];
	        this.fillColor = source["fillColor"];
	        this.align = source["align"];
	        this.lineHeight = source["lineHeight"];
	    }
	}
	export class TemplateCustomSize {
	    width: number;
	    height: number;
	
	    static createFrom(source: any = {}) {
	        return new TemplateCustomSize(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.width = source["width"];
	        this.height = source["height"];
	    }
	}
	export class TemplateSection {
	    id: string;
	    name: string;
	    pageBreakBefore?: boolean;
	    pageBreakAfter?: boolean;
	    condition?: string;
	    loop?: string;
	    loopVariable?: string;
	    paddingLeft?: number;
	    elements: TemplateElement[];
	
	    static createFrom(source: any = {}) {
	        return new TemplateSection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.pageBreakBefore = source["pageBreakBefore"];
	        this.pageBreakAfter = source["pageBreakAfter"];
	        this.condition = source["condition"];
	        this.loop = source["loop"];
	        this.loopVariable = source["loopVariable"];
	        this.paddingLeft = source["paddingLeft"];
	        this.elements = this.convertValues(source["elements"], TemplateElement);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TemplateElement {
	    id: string;
	    type: string;
	    x: number;
	    y: number;
	    width: number;
	    height: number;
	    properties: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new TemplateElement(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.type = source["type"];
	        this.x = source["x"];
	        this.y = source["y"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.properties = source["properties"];
	    }
	}
	export class TemplateStaticRegion {
	    enabled: boolean;
	    height: number;
	    elements: TemplateElement[];
	
	    static createFrom(source: any = {}) {
	        return new TemplateStaticRegion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.height = source["height"];
	        this.elements = this.convertValues(source["elements"], TemplateElement);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TemplateMargins {
	    top: number;
	    right: number;
	    bottom: number;
	    left: number;
	
	    static createFrom(source: any = {}) {
	        return new TemplateMargins(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.top = source["top"];
	        this.right = source["right"];
	        this.bottom = source["bottom"];
	        this.left = source["left"];
	    }
	}
	export class TemplateDocument {
	    orientation: string;
	    unit: string;
	    format: string;
	    margins: TemplateMargins;
	    customSize?: TemplateCustomSize;
	
	    static createFrom(source: any = {}) {
	        return new TemplateDocument(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.orientation = source["orientation"];
	        this.unit = source["unit"];
	        this.format = source["format"];
	        this.margins = this.convertValues(source["margins"], TemplateMargins);
	        this.customSize = this.convertValues(source["customSize"], TemplateCustomSize);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TemplateMetadata {
	    name: string;
	    description?: string;
	    author?: string;
	    created?: string;
	    modified?: string;
	
	    static createFrom(source: any = {}) {
	        return new TemplateMetadata(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.description = source["description"];
	        this.author = source["author"];
	        this.created = source["created"];
	        this.modified = source["modified"];
	    }
	}
	export class TemplateData {
	    version: string;
	    metadata: TemplateMetadata;
	    document: TemplateDocument;
	    fonts?: FontDefinition[];
	    styles: Style[];
	    header?: TemplateStaticRegion;
	    footer?: TemplateStaticRegion;
	    sections: TemplateSection[];
	
	    static createFrom(source: any = {}) {
	        return new TemplateData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.metadata = this.convertValues(source["metadata"], TemplateMetadata);
	        this.document = this.convertValues(source["document"], TemplateDocument);
	        this.fonts = this.convertValues(source["fonts"], FontDefinition);
	        this.styles = this.convertValues(source["styles"], Style);
	        this.header = this.convertValues(source["header"], TemplateStaticRegion);
	        this.footer = this.convertValues(source["footer"], TemplateStaticRegion);
	        this.sections = this.convertValues(source["sections"], TemplateSection);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	

}

