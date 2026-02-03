import { BaseModelWrapper } from "smvp_typescript";
import APIFreeDeeplComV2Translate from "../api_free_deepl_com_v2_translate.js";
import APIFreeDeeplComV2TranslateParameterTranslations from "../../api_free_deepl_com_v2_translate_parameter_translations/api_free_deepl_com_v2_translate_parameter_translations.js";
import ArrayAPIFreeDeeplComV2TranslateParameterTranslations from "../../api_free_deepl_com_v2_translate_parameter_translations/array_api_free_deepl_com_v2_translate_parameter_translations.js";

class APIFreeDeeplComV2TranslateWrapper extends BaseModelWrapper {
    public constructor(map: Record<string,any>) {
        super(map);
    }

    public override fromMap(): APIFreeDeeplComV2Translate {
        const arrayAPIFreeDeeplComV2TranslateParameterTranslations = new Array<APIFreeDeeplComV2TranslateParameterTranslations>;
        for(const itemTranslation of this.map["translations"]) {
            arrayAPIFreeDeeplComV2TranslateParameterTranslations.push(new APIFreeDeeplComV2TranslateParameterTranslations(
                itemTranslation["text"],
                itemTranslation["detected_source_language"]));
        }
        return new APIFreeDeeplComV2Translate(new ArrayAPIFreeDeeplComV2TranslateParameterTranslations(arrayAPIFreeDeeplComV2TranslateParameterTranslations));
    }
}

export default APIFreeDeeplComV2TranslateWrapper;