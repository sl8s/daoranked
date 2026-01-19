import { BaseModelWrapperRepository } from "smvp_typescript";
import BasePostgreSQLService from "../../../services/postgre_sql_service/base_postgre_sql_service";
import ArrayCountryWrapper from "../wrappers/array_country_wrapper";
import CountryWrapper from "../wrappers/country_wrapper";

class CountryWrapperRepository<T extends CountryWrapper, Y extends ArrayCountryWrapper> extends BaseModelWrapperRepository {
    protected readonly basePostgreSQLService: BasePostgreSQLService;

    public constructor(basePostgreSQLService: BasePostgreSQLService) {
        super();
        this.basePostgreSQLService = basePostgreSQLService;
    }

    public override dispose(): void {
    }
}

export default CountryWrapperRepository;