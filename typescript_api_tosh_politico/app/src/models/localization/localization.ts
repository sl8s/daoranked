import { BaseModel } from "smvp_typescript";

class Localization extends BaseModel {
    public readonly languageId: string;
    public readonly key: string;
    public readonly value: string;

    public constructor(id: string, languageId: string, key: string, value: string) {
        super(id);
        this.languageId = languageId;
        this.key = key;
        this.value = value;
    }

    public override clone(): Localization {
        return new Localization(
            this.id, 
            this.languageId,
            this.key,
            this.value);
    }

    public override toMap(): Record<string, any> {
        return {
            "id": this.id,
            "language_id" : this.languageId,
            "key" : this.key,
            "value" : this.value
        };
    }
    
    public override toString(): string {
        return "Localization(id: " + this.id + ", " + 
            "languageId: " + this.languageId + ", " + 
            "key: " + this.key + ", " + 
            "value: " + this.value + ")";
    }
}

export default Localization;