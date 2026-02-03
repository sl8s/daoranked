import { BaseModelWrapperRepository } from "smvp_typescript";
import BasePostgreSQLService from "../../../services/postgre_sql_service/base_postgre_sql_service.js";
import ArrayNewsDayWrapper from "../wrappers/array_news_day_wrapper.js";
import NewsDayWrapper from "../wrappers/news_day_wrapper.js";

class NewsDayWrapperRepository<T extends NewsDayWrapper, Y extends ArrayNewsDayWrapper> extends BaseModelWrapperRepository {
    protected readonly basePostgreSQLService: BasePostgreSQLService;

    public constructor(basePostgreSQLService: BasePostgreSQLService) {
        super();
        this.basePostgreSQLService = basePostgreSQLService;
    }

    public override dispose(): void {
    }
}

export default NewsDayWrapperRepository;