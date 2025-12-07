export namespace main {
	
	export class Style {
	    name: string;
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
	        this.fontFamily = source["fontFamily"];
	        this.fontSize = source["fontSize"];
	        this.fontStyle = source["fontStyle"];
	        this.textColor = source["textColor"];
	        this.fillColor = source["fillColor"];
	        this.align = source["align"];
	        this.lineHeight = source["lineHeight"];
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
	export class TemplateSection {
	    id: string;
	    name: string;
	    elements: TemplateElement[];
	
	    static createFrom(source: any = {}) {
	        return new TemplateSection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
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
	export class TemplateData {
	    name: string;
	    description: string;
	    pageSize: string;
	    orientation: string;
	    margins: Record<string, number>;
	    sections: TemplateSection[];
	    styles: Style[];
	
	    static createFrom(source: any = {}) {
	        return new TemplateData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.description = source["description"];
	        this.pageSize = source["pageSize"];
	        this.orientation = source["orientation"];
	        this.margins = source["margins"];
	        this.sections = this.convertValues(source["sections"], TemplateSection);
	        this.styles = this.convertValues(source["styles"], Style);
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

