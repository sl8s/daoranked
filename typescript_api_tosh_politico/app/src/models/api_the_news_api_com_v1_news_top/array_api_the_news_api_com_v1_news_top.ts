import { BaseArrayModel } from "smvp_typescript";
import APITheNewsAPIComV1NewsTop from "./api_the_news_api_com_v1_news_top.js";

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

    public getArrayMapByData(): Array<Record<string,any>> {
        const arrayMapByData = Array<Record<string,any>>();
        for(const itemModel of this.arrayModel) {
            arrayMapByData.push(...itemModel.data.toArrayMap());
        }
        return arrayMapByData;
    }
}

export default ArrayAPITheNewsAPIComV1NewsTop;