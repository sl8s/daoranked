import { BaseModelWrapperRepository } from "smvp_typescript";
import BasePostgreSQLService from "../../../services/postgre_sql_service/base_postgre_sql_service";
import ArrayLocalizationWrapper from "../wrappers/array_localization_wrapper";
import LocalizationWrapper from "../wrappers/localization_wrapper";

class LocalizationWrapperRepository<T extends LocalizationWrapper, Y extends ArrayLocalizationWrapper> extends BaseModelWrapperRepository {
    protected readonly basePostgreSQLService: BasePostgreSQLService;

    public constructor(basePostgreSQLService: BasePostgreSQLService) {
        super();
        this.basePostgreSQLService = basePostgreSQLService;
    }

    public override dispose(): void {
    }
}

export default LocalizationWrapperRepository;