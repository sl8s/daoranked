import APIFreeDeeplComV2TranslateParameterTranslations from "../api_free_deepl_com_v2_translate_parameter_translations.js";
import ArrayAPIFreeDeeplComV2TranslateParameterTranslations from "../array_api_free_deepl_com_v2_translate_parameter_translations.js";
import APIFreeDeeplComV2TranslateParameterTranslationsWrapper from "./api_free_deepl_com_v2_translate_parameter_translations_wrapper.js";
import { BaseArrayModelWrapper } from "smvp_typescript";

class ArrayAPIFreeDeeplComV2TranslateParameterTranslationsWrapper extends BaseArrayModelWrapper {
    public constructor(arrayMap: Array<Record<string,any>>) {
        super(arrayMap);
    }
    
    public override fromArrayMap(): ArrayAPIFreeDeeplComV2TranslateParameterTranslations<APIFreeDeeplComV2TranslateParameterTranslations> {
        const arrayModel = new Array<APIFreeDeeplComV2TranslateParameterTranslations>();
        for(const itemMap of this.arrayMap) {
            const modelWrapper = new APIFreeDeeplComV2TranslateParameterTranslationsWrapper(itemMap);
            arrayModel.push(modelWrapper.fromMap());
        }
        return new ArrayAPIFreeDeeplComV2TranslateParameterTranslations(arrayModel);
    }
}

export default ArrayAPIFreeDeeplComV2TranslateParameterTranslationsWrapper;