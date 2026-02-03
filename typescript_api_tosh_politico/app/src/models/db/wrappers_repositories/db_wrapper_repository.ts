import { BaseModelWrapperRepository, EnumGuilty, LocalException, ResultArrayModelWrapper } from "smvp_typescript";
import ArrayDBWrapper from "../wrappers/array_db_wrapper.js";
import DBWrapper from "../wrappers/db_wrapper.js";
import BasePostgreSQLService from "../../../services/postgre_sql_service/base_postgre_sql_service.js";

class DBWrapperRepository<T extends DBWrapper, Y extends ArrayDBWrapper> extends BaseModelWrapperRepository {
    protected readonly arrayBasePostgreSQLService: Array<BasePostgreSQLService>;

    public constructor(arrayBasePostgreSQLService: Array<BasePostgreSQLService>) {
        super();
        this.arrayBasePostgreSQLService = arrayBasePostgreSQLService;
    }

    public override dispose(): void {
    }

    public async getArrayDBFromArrayPostgreSQLServiceThatDatabasesAreAlive(): Promise<ResultArrayModelWrapper<Y>> {
        try {
            if(this.arrayBasePostgreSQLService.length <= 0) {
                return ResultArrayModelWrapper.success(new ArrayDBWrapper([]) as Y);
            }
            const arrayMap = new Array<Record<string,any>>();
            for(const itemPostgreSQLService of this.arrayBasePostgreSQLService) {
                const isDBAlive = await itemPostgreSQLService.isDBAlive();
                const hasSuccess = !(isDBAlive.exceptionAdapter.hasException());
                arrayMap.push({
                    "name" : itemPostgreSQLService.constructor.name,
                    "is_alive" : hasSuccess
                });
            }
            return ResultArrayModelWrapper.success(new ArrayDBWrapper(arrayMap) as Y);
        } catch(exception: any) {
            return ResultArrayModelWrapper.exception(new LocalException(
                "DBWrapperRepository",
                "unknown",
                EnumGuilty.device,
                exception.toString()));
        }
    }
}

export default DBWrapperRepository;