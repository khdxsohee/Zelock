export namespace main {
	
	export class Failed {
	    path: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new Failed(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.error = source["error"];
	    }
	}
	export class JobResult {
	    ok: string[];
	    failed: Failed[];
	    skipped: string[];
	    notes: string[];
	
	    static createFrom(source: any = {}) {
	        return new JobResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.failed = this.convertValues(source["failed"], Failed);
	        this.skipped = source["skipped"];
	        this.notes = source["notes"];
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
	export class OpenRequest {
	    mode: string;
	    paths: string[];
	
	    static createFrom(source: any = {}) {
	        return new OpenRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.paths = source["paths"];
	    }
	}
	export class Options {
	    shred: boolean;
	    outDir: string;
	    combine: boolean;
	    name: string;
	    compress: boolean;
	    keyfile: string;
	
	    static createFrom(source: any = {}) {
	        return new Options(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.shred = source["shred"];
	        this.outDir = source["outDir"];
	        this.combine = source["combine"];
	        this.name = source["name"];
	        this.compress = source["compress"];
	        this.keyfile = source["keyfile"];
	    }
	}

}

export namespace strength {
	
	export class Result {
	    score: number;
	    label: string;
	    bits: number;
	    hint: string;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.score = source["score"];
	        this.label = source["label"];
	        this.bits = source["bits"];
	        this.hint = source["hint"];
	    }
	}

}

export namespace vault {
	
	export class Item {
	    path: string;
	    name: string;
	    size: number;
	    isDir: boolean;
	    files: number;
	
	    static createFrom(source: any = {}) {
	        return new Item(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.size = source["size"];
	        this.isDir = source["isDir"];
	        this.files = source["files"];
	    }
	}

}

