import APIFreeDeeplComV2Translate from "../api_free_deepl_com_v2_translate";
import ArrayAPIFreeDeeplComV2Translate from "../array_api_free_deepl_com_v2_translate";
import APIFreeDeeplComV2TranslateWrapper from "./api_free_deepl_com_v2_translate_wrapper";
import { BaseArrayModelWrapper } from "smvp_typescript";

class ArrayAPIFreeDeeplComV2TranslateWrapper extends BaseArrayModelWrapper {
    public constructor(arrayMap: Array<Record<string,any>>) {
        super(arrayMap);
    }
    
    public override fromArrayMap(): ArrayAPIFreeDeeplComV2Translate<APIFreeDeeplComV2Translate> {
        const arrayModel = new Array<APIFreeDeeplComV2Translate>();
        for(const itemMap of this.arrayMap) {
            const modelWrapper = new APIFreeDeeplComV2TranslateWrapper(itemMap);
            arrayModel.push(modelWrapper.fromMap());
        }
        return new ArrayAPIFreeDeeplComV2Translate(arrayModel);
    }
}

export default ArrayAPIFreeDeeplComV2TranslateWrapper;