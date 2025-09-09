export namespace main {
	
	export class ContainerDTO {
	    id: number;
	    filename: string;
	    filehash: string;
	
	    static createFrom(source: any = {}) {
	        return new ContainerDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.filename = source["filename"];
	        this.filehash = source["filehash"];
	    }
	}
	export class InscriptionDTO {
	    id: number;
	    txid: string;
	    funded: boolean;
	    spent: boolean;
	    group: boolean;
	    group_hash?: string;
	    container_ids: number[];
	
	    static createFrom(source: any = {}) {
	        return new InscriptionDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.txid = source["txid"];
	        this.funded = source["funded"];
	        this.spent = source["spent"];
	        this.group = source["group"];
	        this.group_hash = source["group_hash"];
	        this.container_ids = source["container_ids"];
	    }
	}
	export class WalletDTO {
	    label: string;
	    address: string;
	    isTestnet?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WalletDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.address = source["address"];
	        this.isTestnet = source["isTestnet"];
	    }
	}
	export class ProfileDTO {
	    name: string;
	    age?: number;
	    isTestnet?: boolean;
	    wallets: WalletDTO[];
	    containers: ContainerDTO[];
	    inscriptions: InscriptionDTO[];
	
	    static createFrom(source: any = {}) {
	        return new ProfileDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.age = source["age"];
	        this.isTestnet = source["isTestnet"];
	        this.wallets = this.convertValues(source["wallets"], WalletDTO);
	        this.containers = this.convertValues(source["containers"], ContainerDTO);
	        this.inscriptions = this.convertValues(source["inscriptions"], InscriptionDTO);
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
	export class SplitResult {
	    new_address: string;
	    txid: string;
	
	    static createFrom(source: any = {}) {
	        return new SplitResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.new_address = source["new_address"];
	        this.txid = source["txid"];
	    }
	}

}

