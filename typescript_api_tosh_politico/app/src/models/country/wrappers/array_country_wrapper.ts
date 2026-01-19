import Country from "../country";
import ArrayCountry from "../array_country";
import CountryWrapper from "./country_wrapper";
import { BaseArrayModelWrapper } from "smvp_typescript";

class ArrayCountryWrapper extends BaseArrayModelWrapper {
    public constructor(arrayMap: Array<Record<string,any>>) {
        super(arrayMap);
    }
    
    public override fromArrayMap(): ArrayCountry<Country> {
        const arrayModel = new Array<Country>();
        for(const itemMap of this.arrayMap) {
            const modelWrapper = new CountryWrapper(itemMap);
            arrayModel.push(modelWrapper.fromMap());
        }
        return new ArrayCountry(arrayModel);
    }
}

export default ArrayCountryWrapper;