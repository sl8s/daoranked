import APITheNewsAPIComV1NewsTopParameterData from "../api_the_news_api_com_v1_news_top_parameter_data.js";
import ArrayAPITheNewsAPIComV1NewsTopParameterData from "../array_api_the_news_api_com_v1_news_top_parameter_data.js";
import APITheNewsAPIComV1NewsTopParameterDataWrapper from "./api_the_news_api_com_v1_news_top_parameter_data_wrapper.js";
import { BaseArrayModelWrapper } from "smvp_typescript";

class ArrayAPITheNewsAPIComV1NewsTopParameterDataWrapper extends BaseArrayModelWrapper {
    public constructor(arrayMap: Array<Record<string,any>>) {
        super(arrayMap);
    }
    
    public override fromArrayMap(): ArrayAPITheNewsAPIComV1NewsTopParameterData<APITheNewsAPIComV1NewsTopParameterData> {
        const arrayModel = new Array<APITheNewsAPIComV1NewsTopParameterData>();
        for(const itemMap of this.arrayMap) {
            const modelWrapper = new APITheNewsAPIComV1NewsTopParameterDataWrapper(itemMap);
            arrayModel.push(modelWrapper.fromMap());
        }
        return new ArrayAPITheNewsAPIComV1NewsTopParameterData(arrayModel);
    }
}

export default ArrayAPITheNewsAPIComV1NewsTopParameterDataWrapper;