import { BaseModelWrapperRepository, EnumGuilty, LocalException, ResultArrayModelWrapper } from "smvp_typescript";
import BasePostgreSQLService from "../../../services/postgre_sql_service/base_postgre_sql_service.js";
import ArrayLanguageWrapper from "../wrappers/array_language_wrapper.js";
import LanguageWrapper from "../wrappers/language_wrapper.js";

class LanguageWrapperRepository<T extends LanguageWrapper, Y extends ArrayLanguageWrapper> extends BaseModelWrapperRepository {
    protected readonly basePostgreSQLService: BasePostgreSQLService;

    public constructor(basePostgreSQLService: BasePostgreSQLService) {
        super();
        this.basePostgreSQLService = basePostgreSQLService;
    }

    public override dispose(): void {
    }

    public async getArrayLanguageFromPostgreSQLServiceWhereSortedByLanguageCode(): Promise<ResultArrayModelWrapper<Y>> {
        try {
            const resultSqlQuery = await this.basePostgreSQLService.request(async (clientBase) => {
                return await clientBase.query("SELECT * FROM language ORDER BY language_code");
            });
            if((resultSqlQuery?.rows.length ?? 0) <= 0) {
                return ResultArrayModelWrapper.success(new ArrayLanguageWrapper([]) as Y);
            }
            const arrayMap = new Array<Record<string,any>>();
            for(const row of resultSqlQuery?.rows ?? []) {
                arrayMap.push({
                    "id" : row.id,
                    "name" : row.name,
                    "language_code" : row.language_code
                });
            }
            return ResultArrayModelWrapper.success(new ArrayLanguageWrapper(arrayMap) as Y);
        } catch(exception: any) {
            return ResultArrayModelWrapper.exception(new LocalException(
                "LanguageWrapperRepository",
                "unknown",
                EnumGuilty.device,
                exception.toString()));
        }
    }
}

export default LanguageWrapperRepository;