import { BaseModelWrapperRepository } from "smvp_typescript";
import BasePostgreSQLService from "../../../services/postgre_sql_service/base_postgre_sql_service";
import ArrayLanguageWrapper from "../wrappers/array_language_wrapper";
import LanguageWrapper from "../wrappers/language_wrapper";

class LanguageWrapperRepository<T extends LanguageWrapper, Y extends ArrayLanguageWrapper> extends BaseModelWrapperRepository {
    protected readonly basePostgreSQLService: BasePostgreSQLService;

    public constructor(basePostgreSQLService: BasePostgreSQLService) {
        super();
        this.basePostgreSQLService = basePostgreSQLService;
    }

    public override dispose(): void {
    }
}

export default LanguageWrapperRepository;