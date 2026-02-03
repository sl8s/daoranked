import APITheNewsAPIComV1NewsTopParameterMeta from "../api_the_news_api_com_v1_news_top_parameter_meta.js";
import ArrayAPITheNewsAPIComV1NewsTopParameterMeta from "../array_api_the_news_api_com_v1_news_top_parameter_meta.js";
import APITheNewsAPIComV1NewsTopParameterMetaWrapper from "./api_the_news_api_com_v1_news_top_parameter_meta_wrapper.js";
import { BaseArrayModelWrapper } from "smvp_typescript";

class ArrayAPITheNewsAPIComV1NewsTopParameterMetaWrapper extends BaseArrayModelWrapper {
    public constructor(arrayMap: Array<Record<string,any>>) {
        super(arrayMap);
    }
    
    public override fromArrayMap(): ArrayAPITheNewsAPIComV1NewsTopParameterMeta<APITheNewsAPIComV1NewsTopParameterMeta> {
        const arrayModel = new Array<APITheNewsAPIComV1NewsTopParameterMeta>();
        for(const itemMap of this.arrayMap) {
            const modelWrapper = new APITheNewsAPIComV1NewsTopParameterMetaWrapper(itemMap);
            arrayModel.push(modelWrapper.fromMap());
        }
        return new ArrayAPITheNewsAPIComV1NewsTopParameterMeta(arrayModel);
    }
}

export default ArrayAPITheNewsAPIComV1NewsTopParameterMetaWrapper;