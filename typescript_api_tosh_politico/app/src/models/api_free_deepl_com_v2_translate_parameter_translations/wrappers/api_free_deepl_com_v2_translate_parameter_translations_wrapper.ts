import { BaseModelWrapper } from "smvp_typescript";
import APIFreeDeeplComV2TranslateParameterTranslations from "../api_free_deepl_com_v2_translate_parameter_translations.js";

class APIFreeDeeplComV2TranslateParameterTranslationsWrapper extends BaseModelWrapper {
    public constructor(map: Record<string,any>) {
        super(map);
    }

    public override fromMap(): APIFreeDeeplComV2TranslateParameterTranslations {
        return new APIFreeDeeplComV2TranslateParameterTranslations(
            this.map["text"],
            this.map["detected_source_language"]);
    }
}

export default APIFreeDeeplComV2TranslateParameterTranslationsWrapper;