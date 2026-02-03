import { BaseModelWrapper } from "smvp_typescript";
import Country from "../country.js";

class CountryWrapper extends BaseModelWrapper {
    public constructor(map: Record<string,any>) {
        super(map);
    }

    public override fromMap(): Country {
        return new Country(
            this.map["id"],
            this.map["name"],
            this.map["locale_code"]);
    }
}

export default CountryWrapper;