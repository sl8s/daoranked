import { debugPrintMethod, ExceptionAdapter } from "smvp_typescript";
import APITheNewsAPIComV1NewsTopWrapperRepository from "../models/api_the_news_api_com_v1_news_top/wrappers_repositories/api_the_news_api_com_v1_news_top_wrapper_repository.js";
import CountryWrapperRepository from "../models/country/wrappers_repositories/country_wrapper_repository.js";
import DefaultPostgreSQLService from "../services/postgre_sql_service/default_postgre_sql_service.js";
import Algorithms from "../utilities/algorithms.js";

async function generatedPoliticalNewsJSONScript(): Promise<void> {
    const countryWrapperRepository = new CountryWrapperRepository(DefaultPostgreSQLService.instance);
    const aPITheNewsAPIComV1NewsTopWrapperRepository = new APITheNewsAPIComV1NewsTopWrapperRepository();
    const resultArrayCountry = await countryWrapperRepository.getArrayCountryFromJSONFile();
    const hasExceptionInTheResultArrayCountry = resultArrayCountry.exceptionAdapter.hasException();
    if(hasExceptionInTheResultArrayCountry) {
        a0QQGeneratedPoliticalNewsJSONScriptQQHasExceptionInTheResultArrayCountry(resultArrayCountry.exceptionAdapter);
        return;
    }
    const arrayCountry = resultArrayCountry.data!.fromArrayMap();
    const arrayLocaleCodeByArrayCountry = arrayCountry.getArrayLocaleCode();
    const currentTime = Date.now();
    const resultArrayAPITheNewsAPIComV1NewsTop = await aPITheNewsAPIComV1NewsTopWrapperRepository.getArrayAPITheNewsAPIComV1NewsTopByPublishedOnAndArrayLocaleCode(
        Algorithms.getFormattedDateForPreviousDayFromMillisecondsAndTemplate(currentTime,"YYYY-MM-DD"),
        arrayLocaleCodeByArrayCountry);
    const hasExceptionInTheResultArrayAPITheNewsAPIComV1NewsTop = resultArrayAPITheNewsAPIComV1NewsTop.exceptionAdapter.hasException();
    if(hasExceptionInTheResultArrayAPITheNewsAPIComV1NewsTop) {
        a1QQGeneratedPoliticalNewsJSONScriptQQHasExceptionInTheResultArrayAPITheNewsAPIComV1NewsTop(resultArrayCountry.exceptionAdapter);
        return;
    }
    const arrayAPITheNewsAPIComV1NewsTop = resultArrayAPITheNewsAPIComV1NewsTop.data!.fromArrayMap();
    const mapByArrayData = arrayAPITheNewsAPIComV1NewsTop.getMapByArrayDataFromPublishedAtAndArrayLocaleCode(currentTime, arrayLocaleCodeByArrayCountry);
    // Request in the language.json
    // Request in the TranslateAPI (for) from language_code and ???
    // Update response json
    // Request in the localization.json by language_id and key (locale_code by Country)
    // Update response json
    // Write data in the file
}

function a0QQGeneratedPoliticalNewsJSONScriptQQHasExceptionInTheResultArrayCountry(exceptionAdapter: ExceptionAdapter): void {
    debugPrintMethod("a0QQGeneratedPoliticalNewsJSONScriptQQHasExceptionInTheResultArrayCountry");
    // Write "ExceptionAdapter" in the file
}

function a1QQGeneratedPoliticalNewsJSONScriptQQHasExceptionInTheResultArrayAPITheNewsAPIComV1NewsTop(exceptionAdapter: ExceptionAdapter): void {
    debugPrintMethod("a1QQGeneratedPoliticalNewsJSONScriptQQHasExceptionInTheResultArrayAPITheNewsAPIComV1NewsTop");
    // Write "ExceptionAdapter" in the file
}

generatedPoliticalNewsJSONScript();

