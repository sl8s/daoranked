import { BaseModel } from "smvp_typescript";
import ArrayAPIFreeDeeplComV2TranslateParameterTranslations from "../api_free_deepl_com_v2_translate_parameter_translations/array_api_free_deepl_com_v2_translate_parameter_translations.js";
import APIFreeDeeplComV2TranslateParameterTranslations from "../api_free_deepl_com_v2_translate_parameter_translations/api_free_deepl_com_v2_translate_parameter_translations.js";

class APIFreeDeeplComV2Translate extends BaseModel {
    public readonly translations: ArrayAPIFreeDeeplComV2TranslateParameterTranslations<APIFreeDeeplComV2TranslateParameterTranslations>;

    public constructor(translations: ArrayAPIFreeDeeplComV2TranslateParameterTranslations<APIFreeDeeplComV2TranslateParameterTranslations>) {
        super("");
        this.translations = translations;
    }

    public override clone(): APIFreeDeeplComV2Translate {
        return new APIFreeDeeplComV2Translate(this.translations.clone());
    }

    public override toMap(): Record<string, any> {
        return {
            "translations" : this.translations.toArrayMap()
        };
    }
    
    public override toString(): string {
        return "APIFreeDeeplComV2Translate(translations: " + this.translations.toString() + ")";
    }
}

export default APIFreeDeeplComV2Translate;