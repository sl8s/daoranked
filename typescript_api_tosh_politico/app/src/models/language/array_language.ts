import { BaseArrayModel } from "smvp_typescript";
import Language from "./language.js";
import Algorithms from "../../utilities/algorithms.js";

class ArrayLanguage<T extends Language> extends BaseArrayModel<T> {
    public constructor(arrayModel: Array<T>) {
        super(arrayModel);
    }

    public override clone(): ArrayLanguage<T> {
        const newArrayModel = new Array<T>();
        for(const itemModel of this.arrayModel) {
            newArrayModel.push(itemModel.clone() as T);
        }
        return new ArrayLanguage(newArrayModel);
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
        return "ArrayLanguage(arrayModel: [" + str + "])";
    }

    public getArrayId(): Array<string> {
        const arrayId = new Array<string>();
        for(const itemModel of this.arrayModel) {
            arrayId.push(itemModel.id);
        }
        return arrayId;
    }

    public getArrayLanguageCode(): Array<string> {
        const arrayLanguageCode: Array<string> = [];
        for(const itemModel of this.arrayModel) {
            arrayLanguageCode.push(itemModel.languageCode);
        }
        return arrayLanguageCode;
    }

    public getMapMapFromMapMapByArrayLocalizationAndPublishedAtAndArrayLocaleCodeByArrayCountryAndMapArrayMap(mapMapByArrayLocalization: Record<string, Record<string, string>>, publishedAt: number, arrayLocaleCodeByArrayCountry: Array<string>, mapArrayMap: Record<string, Array<Record<string, any>>>): Record<string, Record<string, any>> {
        const mapMap: Record<string, Record<string, any>> = {};
        for(const itemModel of this.arrayModel) {
            mapMap[itemModel.languageCode] = {};
            mapMap[itemModel.languageCode][mapMapByArrayLocalization[itemModel.id]["language"]] = itemModel.name;
            mapMap[itemModel.languageCode][mapMapByArrayLocalization[itemModel.id]["published_at"]] = Algorithms.getFormattedDateForPreviousDayFromMillisecondsAndTemplate(publishedAt, "D MMMM YYYY");
            const arrayMapByMapArrayMap: Array<Record<string, any>> = mapArrayMap[itemModel.languageCode];
            for(const itemLocaleCodeByArrayCountry of arrayLocaleCodeByArrayCountry) {
                const newArrayMap: Array<Record<string,any>> = [];
                let iterationForArrayMapByMapArrayMap: number = 0;
                while(iterationForArrayMapByMapArrayMap < arrayMapByMapArrayMap.length) {
                    const itemMapByMapArrayMap = arrayMapByMapArrayMap[iterationForArrayMapByMapArrayMap];
                    if(itemMapByMapArrayMap["locale"] !== itemLocaleCodeByArrayCountry) {
                        iterationForArrayMapByMapArrayMap++;
                        continue;
                    }
                    newArrayMap.push({
                        [mapMapByArrayLocalization[itemModel.id]["id"]] : itemMapByMapArrayMap["uuid"],
                        [mapMapByArrayLocalization[itemModel.id]["title"]] : itemMapByMapArrayMap["title"],
                        [mapMapByArrayLocalization[itemModel.id]["description"]] : itemMapByMapArrayMap["description"],
                        [mapMapByArrayLocalization[itemModel.id]["keywords"]] : itemMapByMapArrayMap["keywords"],
                        [mapMapByArrayLocalization[itemModel.id]["snippet"]] : itemMapByMapArrayMap["snippet"],
                        [mapMapByArrayLocalization[itemModel.id]["url"]] : itemMapByMapArrayMap["url"],
                        [mapMapByArrayLocalization[itemModel.id]["image_url"]] : itemMapByMapArrayMap["image_url"],
                        [mapMapByArrayLocalization[itemModel.id]["published_at"]] : itemMapByMapArrayMap["published_at"],
                        [mapMapByArrayLocalization[itemModel.id]["source"]] : itemMapByMapArrayMap["source"],
                        [mapMapByArrayLocalization[itemModel.id]["categories"]] : itemMapByMapArrayMap["categories"]
                    });
                    arrayMapByMapArrayMap.splice(iterationForArrayMapByMapArrayMap, 1);
                }
                mapMap[itemModel.languageCode][mapMapByArrayLocalization[itemModel.id]["locale_code_" + itemLocaleCodeByArrayCountry]] = newArrayMap;
            }
        }
        return mapMap;
    }
}

export default ArrayLanguage;