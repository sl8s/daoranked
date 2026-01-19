import { BaseModel } from "smvp_typescript";

class Country extends BaseModel {
    public readonly name: string;
    public readonly localeCode: string;

    public constructor(id: string, name: string, localeCode: string) {
        super(id);
        this.name = name;
        this.localeCode = localeCode;
    }

    public override clone(): Country {
        return new Country(this.id, this.name, this.localeCode);
    }

    public override toMap(): Record<string, any> {
        return {
            "id" : this.id,
            "name" : this.name,
            "locale_code" : this.localeCode 
        };
    }
    
    public override toString(): string {
        return "Country(id: " + this.id + ", " +
            "name: " + this.name + ", " +
            "localeCode: " + this.localeCode + ")";
    }
}

export default Country;