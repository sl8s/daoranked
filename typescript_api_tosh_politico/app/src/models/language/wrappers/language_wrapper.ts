import { BaseModelWrapper } from "smvp_typescript";
import Language from "../language.js";

class LanguageWrapper extends BaseModelWrapper {
    public constructor(map: Record<string,any>) {
        super(map);
    }

    public override fromMap(): Language {
        return new Language(
            this.map["id"],
            this.map["name"],
            this.map["language_code"]);
    }
}

export default LanguageWrapper;