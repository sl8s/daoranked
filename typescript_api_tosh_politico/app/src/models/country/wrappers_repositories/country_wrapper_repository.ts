import path from "path";
import fs from "fs";
import { BaseModelWrapperRepository, EnumGuilty, LocalException, ResultArrayModelWrapper } from "smvp_typescript";
import BasePostgreSQLService from "../../../services/postgre_sql_service/base_postgre_sql_service.js";
import ArrayCountryWrapper from "../wrappers/array_country_wrapper.js";
import CountryWrapper from "../wrappers/country_wrapper.js";

class CountryWrapperRepository<T extends CountryWrapper, Y extends ArrayCountryWrapper> extends BaseModelWrapperRepository {
    protected readonly basePostgreSQLService: BasePostgreSQLService;

    public constructor(basePostgreSQLService: BasePostgreSQLService) {
        super();
        this.basePostgreSQLService = basePostgreSQLService;
    }

    public override dispose(): void {
    }

    public async getArrayCountryFromJSONFile(): Promise<ResultArrayModelWrapper<Y>> {
        const filePath = path.join(process.cwd(), "assets/data/country.json");
        try {
            const fileContent = await fs.promises.readFile(filePath, "utf8");
            const data = JSON.parse(fileContent);
            const newData: Array<Record<string,any>> = [];
            for(const itemData of data) {
                newData.push({
                    "id" : this.getSafeValue<string>(itemData, "id", ""),
                    "name" : this.getSafeValue<string>(itemData, "name", ""),
                    "locale_code" : this.getSafeValue<string>(itemData, "locale_code", "")
                });
            }
            return ResultArrayModelWrapper.success(new ArrayCountryWrapper(newData) as Y);
        } catch(exception: any) {
            if(exception.code === 'ENOENT') {
                return ResultArrayModelWrapper.exception(new LocalException(
                    "CountryWrapperRepository",
                    "File not found",
                    EnumGuilty.developer,
                    "country.json not found at: " + filePath
                ));
            }
            if(exception instanceof SyntaxError) {
                return ResultArrayModelWrapper.exception(new LocalException(
                    "CountryWrapperRepository",
                    "Invalid JSON",
                    EnumGuilty.developer,
                    "Failed to parse country.json: " + exception.message
                ));
            }
            return ResultArrayModelWrapper.exception(new LocalException(
                "CountryWrapperRepository",
                "unknown",
                EnumGuilty.device,
                exception.toString()));
        }
    }
}

export default CountryWrapperRepository;