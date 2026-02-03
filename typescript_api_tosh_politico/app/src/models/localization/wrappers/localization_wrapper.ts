import { BaseModelWrapper } from "smvp_typescript";
import Localization from "../localization.js";

class LocalizationWrapper extends BaseModelWrapper {
    public constructor(map: Record<string,any>) {
        super(map);
    }

    public override fromMap(): Localization {
        return new Localization(
            this.map["id"],
            this.map["language_id"],
            this.map["key"],
            this.map["value"]);
    }
}

export default LocalizationWrapper;