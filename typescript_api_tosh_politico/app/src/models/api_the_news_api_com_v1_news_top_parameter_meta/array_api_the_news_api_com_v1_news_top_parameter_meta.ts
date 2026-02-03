import { BaseArrayModel } from "smvp_typescript";
import APITheNewsAPIComV1NewsTopParameterMeta from "./api_the_news_api_com_v1_news_top_parameter_meta.js";

class ArrayAPITheNewsAPIComV1NewsTopParameterMeta<T extends APITheNewsAPIComV1NewsTopParameterMeta> extends BaseArrayModel<T> {
    public constructor(arrayModel: Array<T>) {
        super(arrayModel);
    }

    public override clone(): ArrayAPITheNewsAPIComV1NewsTopParameterMeta<T> {
        const newArrayModel = new Array<T>();
        for(const itemModel of this.arrayModel) {
            newArrayModel.push(itemModel.clone() as T);
        }
        return new ArrayAPITheNewsAPIComV1NewsTopParameterMeta(newArrayModel);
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
        return "ArrayAPITheNewsAPIComV1NewsTopParameterMeta(arrayModel: [" + str + "])";
    }
}

export default ArrayAPITheNewsAPIComV1NewsTopParameterMeta;