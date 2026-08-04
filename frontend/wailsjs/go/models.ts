export namespace hw {
	
	export class Drive {
	    kind: string;
	    brand: string;
	    model: string;
	    size: string;
	    label: string;
	
	    static createFrom(source: any = {}) {
	        return new Drive(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.brand = source["brand"];
	        this.model = source["model"];
	        this.size = source["size"];
	        this.label = source["label"];
	    }
	}
	export class MemoryModule {
	    brand: string;
	    part?: string;
	    type?: string;
	    size: string;
	    speed?: string;
	
	    static createFrom(source: any = {}) {
	        return new MemoryModule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.brand = source["brand"];
	        this.part = source["part"];
	        this.type = source["type"];
	        this.size = source["size"];
	        this.speed = source["speed"];
	    }
	}
	export class Info {
	    cpu: string;
	    gpus: string[];
	    ram: string;
	    modules: MemoryModule[];
	    drives: Drive[];
	    os: string;
	    board: string;
	    hostname: string;
	
	    static createFrom(source: any = {}) {
	        return new Info(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cpu = source["cpu"];
	        this.gpus = source["gpus"];
	        this.ram = source["ram"];
	        this.modules = this.convertValues(source["modules"], MemoryModule);
	        this.drives = this.convertValues(source["drives"], Drive);
	        this.os = source["os"];
	        this.board = source["board"];
	        this.hostname = source["hostname"];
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

