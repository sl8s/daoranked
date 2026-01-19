import { BaseModel } from "smvp_typescript";

class Language extends BaseModel {
    public readonly name: string;
    public readonly languageCode: string;

    public constructor(id: string, name: string, languageCode: string) {
        super(id);
        this.name = name;
        this.languageCode = languageCode;
    }

    public override clone(): Language {
        return new Language(this.id, this.name, this.languageCode);
    }

    public override toMap(): Record<string, any> {
        return {
            "id": this.id,
            "name" : this.name,
            "language_code" : this.languageCode
        };
    }
    
    public override toString(): string {
        return "Language(id: " + this.id + ", " + 
            "name: " + this.name + ", " + 
            "languageCode: " + this.languageCode + ")";
    }
}

export default Language;