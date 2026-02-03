import DB from "../db.js";
import ArrayDB from "../array_db.js";
import DBWrapper from "./db_wrapper.js";
import { BaseArrayModelWrapper } from "smvp_typescript";

class ArrayDBWrapper extends BaseArrayModelWrapper {
    public constructor(arrayMap: Array<Record<string,any>>) {
        super(arrayMap);
    }
    
    public override fromArrayMap(): ArrayDB<DB> {
        const arrayModel = new Array<DB>();
        for(const itemMap of this.arrayMap) {
            const modelWrapper = new DBWrapper(itemMap);
            arrayModel.push(modelWrapper.fromMap());
        }
        return new ArrayDB(arrayModel);
    }
}

export default ArrayDBWrapper;