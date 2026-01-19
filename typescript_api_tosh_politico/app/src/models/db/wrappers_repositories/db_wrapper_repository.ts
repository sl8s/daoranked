import { BaseModelWrapperRepository } from "smvp_typescript";
import ArrayDBWrapper from "../wrappers/array_db_wrapper";
import DBWrapper from "../wrappers/db_wrapper";

class DBWrapperRepository<T extends DBWrapper, Y extends ArrayDBWrapper> extends BaseModelWrapperRepository {
    public constructor() {
        super();
    }

    public override dispose(): void {
    }
}

export default DBWrapperRepository;