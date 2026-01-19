import { BaseModel } from "smvp_typescript";

class APITheNewsAPIComV1NewsTopParameterMeta extends BaseModel {
    public readonly found: number;
    public readonly returned: number;
    public readonly limit: number;
    public readonly page: number;

    public constructor(found: number, returned: number, limit: number, page: number) {
        super("");
        this.found = found;
        this.returned = returned;
        this.limit = limit;
        this.page = page;
    }

    public override clone(): APITheNewsAPIComV1NewsTopParameterMeta {
        return new APITheNewsAPIComV1NewsTopParameterMeta(
            this.found,
            this.returned,
            this.limit,
            this.page);
    }

    public override toMap(): Record<string, any> {
        return {
            "found" : this.found,
            "returned" : this.returned,
            "limit" : this.limit,
            "page" : this.page
        };
    }
    
    public override toString(): string {
        return "APITheNewsAPIComV1NewsTopParameterMeta(found: " + this.found + ", " + 
            "returned: " + this.returned + ", " +
            "limit: " + this.limit + ", " +
            "page: " + this.page + ")";
    }
}

export default APITheNewsAPIComV1NewsTopParameterMeta;