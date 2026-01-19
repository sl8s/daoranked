import { BaseModel } from "smvp_typescript";

class APIFreeDeeplComV2TranslateParameterTranslations extends BaseModel {
    public readonly text: string;
    public readonly detectedSourceLanguage: string;

    public constructor(text: string, detectedSourceLanguage: string) {
        super("");
        this.text = text;
        this.detectedSourceLanguage = detectedSourceLanguage;
    }

    public override clone(): APIFreeDeeplComV2TranslateParameterTranslations {
        return new APIFreeDeeplComV2TranslateParameterTranslations(this.text, this.detectedSourceLanguage);
    }

    public override toMap(): Record<string, any> {
        return {
            "text" : this.text,
            "detected_source_language" : this.detectedSourceLanguage
        };
    }
    
    public override toString(): string {
        return "APIFreeDeeplComV2TranslateParameterTranslations(text: " + this.text + ", " + 
            "detectedSourceLanguage: " + this.detectedSourceLanguage + ")";
    }
}

export default APIFreeDeeplComV2TranslateParameterTranslations;