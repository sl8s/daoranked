import { BaseArrayModel } from "smvp_typescript";
import APITheNewsAPIComV1NewsTop from "./api_the_news_api_com_v1_news_top.js";
import Algorithms from "../../utilities/algorithms.js";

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

    public getMapByArrayDataFromPublishedAtAndArrayLocaleCode(publishedAt: number, arrayLocaleCode: Array<string>): Record<string,any> {
        const arrayMapByData = Array<Record<string,any>>();
        for(const itemModel of this.arrayModel) {
            arrayMapByData.push(...itemModel.data.toArrayMap());
        }
        const newMap: Record<string,any> = {};
        newMap["published_at"] = Algorithms.getFormattedDateForPreviousDayFromMillisecondsAndTemplate(publishedAt, "DD-MM-YYYY");
        if(arrayMapByData.length <= 0) {
            return newMap;
        }
        for(const itemLocaleCode of arrayLocaleCode) {
            const newArrayMap: Array<Record<string,any>> = [];
            let iteration: number = 0;
            while(iteration < arrayMapByData.length) {
                const itemMapByData = arrayMapByData[iteration];
                if(itemMapByData["locale"] !== itemLocaleCode) {
                    iteration++;
                    continue;
                }
                newArrayMap.push({
                    "uuid" : itemMapByData["uuid"],
                    "title" : itemMapByData["title"],
                    "description" : itemMapByData["description"],
                    "keywords" : itemMapByData["keywords"],
                    "snippet" : itemMapByData["snippet"],
                    "url" : itemMapByData["url"],
                    "image_url" : itemMapByData["image_url"],
                    "language" : itemMapByData["language"],
                    "published_at" : itemMapByData["published_at"],
                    "source" : itemMapByData["source"],
                    "categories" : itemMapByData["categories"]
                });
                arrayMapByData.splice(iteration, 1);
            }
            newMap["locale_code_" + itemLocaleCode] = newArrayMap;
        }
        return newMap;
    }
}

export default ArrayAPITheNewsAPIComV1NewsTop;