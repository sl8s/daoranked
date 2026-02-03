import NewsDay from "../news_day.js";
import ArrayNewsDay from "../array_news_day.js";
import NewsDayWrapper from "./news_day_wrapper.js";
import { BaseArrayModelWrapper } from "smvp_typescript";

class ArrayNewsDayWrapper extends BaseArrayModelWrapper {
    public constructor(arrayMap: Array<Record<string,any>>) {
        super(arrayMap);
    }
    
    public override fromArrayMap(): ArrayNewsDay<NewsDay> {
        const arrayModel = new Array<NewsDay>();
        for(const itemMap of this.arrayMap) {
            const modelWrapper = new NewsDayWrapper(itemMap);
            arrayModel.push(modelWrapper.fromMap());
        }
        return new ArrayNewsDay(arrayModel);
    }
}

export default ArrayNewsDayWrapper;