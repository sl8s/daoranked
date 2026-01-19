import { BaseModelWrapperRepository } from "smvp_typescript";
import APIFreeDeeplComV2TranslateWrapper from "../wrappers/api_free_deepl_com_v2_translate_wrapper";
import ArrayAPIFreeDeeplComV2TranslateWrapper from "../wrappers/array_api_free_deepl_com_v2_translate_wrapper";

class APIFreeDeeplComV2TranslateWrapperRepository<T extends APIFreeDeeplComV2TranslateWrapper, Y extends ArrayAPIFreeDeeplComV2TranslateWrapper> extends BaseModelWrapperRepository {
    public constructor() {
        super();
    }

    public override dispose(): void {
    }
}

export default APIFreeDeeplComV2TranslateWrapperRepository;