import Language from "../language";
import ArrayLanguage from "../array_language";
import LanguageWrapper from "./language_wrapper";
import { BaseArrayModelWrapper } from "smvp_typescript";

class ArrayLanguageWrapper extends BaseArrayModelWrapper {
    public constructor(arrayMap: Array<Record<string,any>>) {
        super(arrayMap);
    }
    
    public override fromArrayMap(): ArrayLanguage<Language> {
        const arrayModel = new Array<Language>();
        for(const itemMap of this.arrayMap) {
            const modelWrapper = new LanguageWrapper(itemMap);
            arrayModel.push(modelWrapper.fromMap());
        }
        return new ArrayLanguage(arrayModel);
    }
}

export default ArrayLanguageWrapper;