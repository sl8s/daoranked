import { BaseArrayModel } from "smvp_typescript";
import Country from "./country.js";

class ArrayCountry<T extends Country> extends BaseArrayModel<T> {
    public constructor(arrayModel: Array<T>) {
        super(arrayModel);
    }

    public override clone(): ArrayCountry<T> {
        const newArrayModel = new Array<T>();
        for(const itemModel of this.arrayModel) {
            newArrayModel.push(itemModel.clone() as T);
        }
        return new ArrayCountry(newArrayModel);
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
        return "ArrayCountry(arrayModel: [" + str + "])";
    }

    public getArrayLocaleCode(): Array<string> {
        const arrayLocaleCode = new Array<string>();
        for(const itemModel of this.arrayModel) {
            arrayLocaleCode.push(itemModel.localeCode);
        }
        return arrayLocaleCode;
    }
}

export default ArrayCountry;