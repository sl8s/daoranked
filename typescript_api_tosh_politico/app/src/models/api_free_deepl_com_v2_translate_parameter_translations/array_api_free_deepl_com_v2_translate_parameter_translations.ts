import { BaseArrayModel } from "smvp_typescript";
import APIFreeDeeplComV2TranslateParameterTranslations from "./api_free_deepl_com_v2_translate_parameter_translations.js";

class ArrayAPIFreeDeeplComV2TranslateParameterTranslations<T extends APIFreeDeeplComV2TranslateParameterTranslations> extends BaseArrayModel<T> {
    public constructor(arrayModel: Array<T>) {
        super(arrayModel);
    }

    public override clone(): ArrayAPIFreeDeeplComV2TranslateParameterTranslations<T> {
        const newArrayModel = new Array<T>();
        for(const itemModel of this.arrayModel) {
            newArrayModel.push(itemModel.clone() as T);
        }
        return new ArrayAPIFreeDeeplComV2TranslateParameterTranslations(newArrayModel);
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
        return "ArrayAPIFreeDeeplComV2TranslateParameterTranslations(arrayModel: [" + str + "])";
    }
}

export default ArrayAPIFreeDeeplComV2TranslateParameterTranslations;