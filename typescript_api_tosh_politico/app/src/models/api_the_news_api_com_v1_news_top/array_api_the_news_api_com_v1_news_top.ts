import { BaseArrayModel } from "smvp_typescript";
import APITheNewsAPIComV1NewsTop from "./api_the_news_api_com_v1_news_top.js";
import ArrayAPITheNewsAPIComV1NewsTopParameterData from "../api_the_news_api_com_v1_news_top_parameter_data/array_api_the_news_api_com_v1_news_top_parameter_data.js";
import APITheNewsAPIComV1NewsTopParameterData from "../api_the_news_api_com_v1_news_top_parameter_data/api_the_news_api_com_v1_news_top_parameter_data.js";

class ArrayAPITheNewsAPIComV1NewsTop<T extends APITheNewsAPIComV1NewsTop> extends BaseArrayModel<T> {
    public constructor(arrayModel: Array<T>) {
        super(arrayModel);
    }

    public override clone(): ArrayAPITheNewsAPIComV1NewsTop<T> {
        const newArrayModel = new Array<T>();
        for(const itemModel of this.arrayModel) {
            newArrayModel.push(itemModel.clone() as T);
        }
        return new ArrayAPITheNewsAPIComV1NewsTop(newArrayModel);
    }

    public override toArrayMap(): Array<Record<string, any>> {
        const arrayMap = Array<Record<string,any>>();
        for(const itemModel of this.arrayModel) {
            arrayMap.push(itemModel.toMap());
        }
        return arrayMap; 
    }

    public override toString(): string {
        let str = "\n";
        for(const itemModel of this.arrayModel) {
            str += itemModel.toString() + ",\n";
        }
        return "ArrayAPITheNewsAPIComV1NewsTop(arrayModel: [" + str + "])";
    }

    public getArrayAPITheNewsAPIComV1NewsTopParameterData(): ArrayAPITheNewsAPIComV1NewsTopParameterData<APITheNewsAPIComV1NewsTopParameterData> {
        const arrayAPITheNewsAPIComV1NewsTopParameterData: Array<APITheNewsAPIComV1NewsTopParameterData> = [];
        for(const itemModel of this.arrayModel) {
            arrayAPITheNewsAPIComV1NewsTopParameterData.push(...itemModel.data.clone().arrayModel);
        }
        return new ArrayAPITheNewsAPIComV1NewsTopParameterData<APITheNewsAPIComV1NewsTopParameterData>(arrayAPITheNewsAPIComV1NewsTopParameterData);
    }
}

export default ArrayAPITheNewsAPIComV1NewsTop;