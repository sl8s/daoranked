import { BaseModelWrapperRepository } from "smvp_typescript";
import APIFreeDeeplComV2TranslateParameterTranslationsWrapper from "../wrappers/api_free_deepl_com_v2_translate_parameter_translations_wrapper.js";
import ArrayAPIFreeDeeplComV2TranslateParameterTranslationsWrapper from "../wrappers/array_api_free_deepl_com_v2_translate_parameter_translations_wrapper.js";

class APIFreeDeeplComV2TranslateParameterTranslationsWrapperRepository<T extends APIFreeDeeplComV2TranslateParameterTranslationsWrapper, Y extends ArrayAPIFreeDeeplComV2TranslateParameterTranslationsWrapper> extends BaseModelWrapperRepository {
    public constructor() {
        super();
    }

    public override dispose(): void {
    }
}

export default APIFreeDeeplComV2TranslateParameterTranslationsWrapperRepository;