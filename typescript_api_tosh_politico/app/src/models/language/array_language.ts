import { BaseArrayModel } from "smvp_typescript";
import Language from "./language.js";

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
}

export default ArrayLanguage;