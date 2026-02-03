import { BaseModelWrapper } from "smvp_typescript";
import DB from "../db.js";

class DBWrapper extends BaseModelWrapper {
    public constructor(map: Record<string,any>) {
        super(map);
    }

    public override fromMap(): DB {
        return new DB(
            this.map["name"], 
            this.map["is_alive"]);
    }
}

export default DBWrapper;