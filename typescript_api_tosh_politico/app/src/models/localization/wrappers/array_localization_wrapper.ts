import Localization from "../localization.js";
import ArrayLocalization from "../array_localization.js";
import LocalizationWrapper from "./localization_wrapper.js";
import { BaseArrayModelWrapper } from "smvp_typescript";

class ArrayLocalizationWrapper extends BaseArrayModelWrapper {
    public constructor(arrayMap: Array<Record<string,any>>) {
        super(arrayMap);
    }
    
    public override fromArrayMap(): ArrayLocalization<Localization> {
        const arrayModel = new Array<Localization>();
        for(const itemMap of this.arrayMap) {
            const modelWrapper = new LocalizationWrapper(itemMap);
            arrayModel.push(modelWrapper.fromMap());
        }
        return new ArrayLocalization(arrayModel);
    }
}

export default ArrayLocalizationWrapper;