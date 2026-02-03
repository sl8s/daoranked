import { BaseModelWrapperRepository, EnumGuilty, LocalException, ResultArrayModelWrapper } from "smvp_typescript";
import BasePostgreSQLService from "../../../services/postgre_sql_service/base_postgre_sql_service.js";
import ArrayLocalizationWrapper from "../wrappers/array_localization_wrapper.js";
import LocalizationWrapper from "../wrappers/localization_wrapper.js";

class LocalizationWrapperRepository<T extends LocalizationWrapper, Y extends ArrayLocalizationWrapper> extends BaseModelWrapperRepository {
    protected readonly basePostgreSQLService: BasePostgreSQLService;

    public constructor(basePostgreSQLService: BasePostgreSQLService) {
        super();
        this.basePostgreSQLService = basePostgreSQLService;
    }

    public override dispose(): void {
    }

    public async getArrayLocalizationFromPostgreSQLServiceByArrayKeys(arrayKeys: Array<string>): Promise<ResultArrayModelWrapper<Y>> {
        try {
            const resultSqlQuery = await this.basePostgreSQLService.request(async (clientBase) => {
                return await clientBase.query("SELECT * FROM localization WHERE key IN ($1)", [ arrayKeys ]);
            });
            if((resultSqlQuery?.rows.length ?? 0) <= 0) {
                return ResultArrayModelWrapper.success(new ArrayLocalizationWrapper([]) as Y);
            }
            const arrayMap = new Array<Record<string,any>>();
            for(const row of resultSqlQuery?.rows ?? []) {
                arrayMap.push({
                    "id" : row.id,
                    "language_id" : row.language_id,
                    "key" : row.key,
                    "value" : row.value
                });
            }
            return ResultArrayModelWrapper.success(new ArrayLocalizationWrapper(arrayMap) as Y);
        } catch(exception: any) {
            return ResultArrayModelWrapper.exception(new LocalException(
                "LocalizationWrapperRepository",
                "unknown",
                EnumGuilty.device,
                exception.toString()));
        }
    }
}

export default LocalizationWrapperRepository;