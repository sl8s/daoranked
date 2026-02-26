import { BaseArrayModel } from "smvp_typescript";
import Localization from "./localization.js";

class ArrayLocalization<T extends Localization> extends BaseArrayModel<T> {
    public constructor(arrayModel: Array<T>) {
        super(arrayModel);
    }

    public override clone(): ArrayLocalization<T> {
        const newArrayModel = new Array<T>();
        for(const itemModel of this.arrayModel) {
            newArrayModel.push(itemModel.clone() as T);
        }
        return new ArrayLocalization(newArrayModel);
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
        return "ArrayLocalization(arrayModel: [" + str + "])";
    }

    public getArrayValue(): Array<string> {
        const arrayValue = new Array<string>();
        for(const itemModel of this.arrayModel) {
            arrayValue.push(itemModel.value);
        }
        return arrayValue;
    }

    public getMapMap(): Record<string, Record<string, string>> {
        const mapMap: Record<string, Record<string, string>> = {};
        for(const itemModel of this.arrayModel) {
            if(itemModel.languageId in mapMap) {
                mapMap[itemModel.languageId][itemModel.key] = itemModel.value;
                continue;     
            }
            mapMap[itemModel.languageId] = {};
            mapMap[itemModel.languageId][itemModel.key] = itemModel.value;
        }
        return mapMap;
    }

    public sortFromArrayLanguageIdByLanguageId(arrayLanguageId: Array<string>): void {
        if(this.arrayModel.length <= 0 || arrayLanguageId.length <= 0) {
            return;
        }
        const newArrayModel = new Array<T>();
        for(const itemLanguageId of arrayLanguageId) {
            for(const itemModel of this.arrayModel) {
                if(itemModel.languageId === itemLanguageId) {
                    newArrayModel.push(itemModel.clone() as T);
                    continue;
                }
            }
        }
        this.arrayModel.splice(0, this.arrayModel.length);
        this.addFromArray(newArrayModel);
    }

    public sortFromKeyByKey(key: string): void {
        if(this.arrayModel.length <= 0) {
            return;
        }
        let iteration = 0;
        while(iteration < this.arrayModel.length) {
            if(this.arrayModel[iteration].key !== key) {
                this.arrayModel.splice(iteration,1);
                continue;
            }
            iteration++;
        }
    }
}

export default ArrayLocalization;