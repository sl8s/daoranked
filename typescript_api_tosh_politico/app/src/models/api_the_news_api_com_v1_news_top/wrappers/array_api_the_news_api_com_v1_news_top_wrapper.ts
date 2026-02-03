import APITheNewsAPIComV1NewsTop from "../api_the_news_api_com_v1_news_top.js";
import ArrayAPITheNewsAPIComV1NewsTop from "../array_api_the_news_api_com_v1_news_top.js";
import APITheNewsAPIComV1NewsTopWrapper from "./api_the_news_api_com_v1_news_top_wrapper.js";
import { BaseArrayModelWrapper } from "smvp_typescript";

class ArrayAPITheNewsAPIComV1NewsTopWrapper extends BaseArrayModelWrapper {
    public constructor(arrayMap: Array<Record<string,any>>) {
        super(arrayMap);
    }
    
    public override fromArrayMap(): ArrayAPITheNewsAPIComV1NewsTop<APITheNewsAPIComV1NewsTop> {
        const arrayModel = new Array<APITheNewsAPIComV1NewsTop>();
        for(const itemMap of this.arrayMap) {
            const modelWrapper = new APITheNewsAPIComV1NewsTopWrapper(itemMap);
            arrayModel.push(modelWrapper.fromMap());
        }
        return new ArrayAPITheNewsAPIComV1NewsTop(arrayModel);
    }
}

export default ArrayAPITheNewsAPIComV1NewsTopWrapper;