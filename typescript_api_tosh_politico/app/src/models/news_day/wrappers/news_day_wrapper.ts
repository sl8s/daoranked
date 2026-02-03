import { BaseModelWrapper } from "smvp_typescript";
import NewsDay from "../news_day.js";

class NewsDayWrapper extends BaseModelWrapper {
    public constructor(map: Record<string,any>) {
        super(map);
    }

    public override fromMap(): NewsDay {
        return new NewsDay(
            this.map["id"],
            this.map["published_at"]);
    }
}

export default NewsDayWrapper;