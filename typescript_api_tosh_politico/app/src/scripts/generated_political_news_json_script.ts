import { debugPrintMethod, ExceptionAdapter } from "smvp_typescript";
import APITheNewsAPIComV1NewsTopWrapperRepository from "../models/api_the_news_api_com_v1_news_top/wrappers_repositories/api_the_news_api_com_v1_news_top_wrapper_repository.js";
import CountryWrapperRepository from "../models/country/wrappers_repositories/country_wrapper_repository.js";
import DefaultPostgreSQLService from "../services/postgre_sql_service/default_postgre_sql_service.js";
import Algorithms from "../utilities/algorithms.js";
import LanguageWrapperRepository from "../models/language/wrappers_repositories/language_wrapper_repository.js";

async function generatedPoliticalNewsJSONScript(): Promise<void> {
    const countryWrapperRepository = new CountryWrapperRepository(DefaultPostgreSQLService.instance);
    const aPITheNewsAPIComV1NewsTopWrapperRepository = new APITheNewsAPIComV1NewsTopWrapperRepository();
    const languageWrapperRepository = new LanguageWrapperRepository(DefaultPostgreSQLService.instance);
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
        a1QQGeneratedPoliticalNewsJSONScriptQQHasExceptionInTheResultArrayAPITheNewsAPIComV1NewsTop(resultArrayAPITheNewsAPIComV1NewsTop.exceptionAdapter);
        return;
    }
    const arrayAPITheNewsAPIComV1NewsTop = resultArrayAPITheNewsAPIComV1NewsTop.data!.fromArrayMap();
    const resultArrayLanguage = await languageWrapperRepository.getArrayLanguageFromJSONFile();
    const hasExceptionInTheResultArrayLanguage = resultArrayLanguage.exceptionAdapter.hasException();
    if(hasExceptionInTheResultArrayLanguage) {
        a2QQGeneratedPoliticalNewsJSONScriptQQHasExceptionInTheResultArrayLanguage(resultArrayLanguage.exceptionAdapter);
        return;
    }
    const arrayMapByData = arrayAPITheNewsAPIComV1NewsTop.getArrayMapByData();
    const arrayLanguage = resultArrayLanguage.data!.fromArrayMap();
    // Request (for (arrayLanguage)) in the TranslateAPI from LanguageCode and ArrayMap where result MapArrayMap ([0] Where key === languageCode (Language))
    // Request in the localization.json
    // Call static method from ArrayMap (Localization) and ArrayMap (Language) where result Map (Where key === key_language_code (Localization and Language))
    // Call static method from MapArrayMap and PublishedAt and ArrayLocaleCode (For locale_code_${locale_code}) and Map where result MapMapArrayMap ([0] Where key === languageCode (Language).[1] Where key === value (Localization))
    // Request write file from MapMapArrayMap
}

function a0QQGeneratedPoliticalNewsJSONScriptQQHasExceptionInTheResultArrayCountry(exceptionAdapter: ExceptionAdapter): void {
    debugPrintMethod("a0QQGeneratedPoliticalNewsJSONScriptQQHasExceptionInTheResultArrayCountry");
    // Request write "ExceptionAdapter" in the file
}

function a1QQGeneratedPoliticalNewsJSONScriptQQHasExceptionInTheResultArrayAPITheNewsAPIComV1NewsTop(exceptionAdapter: ExceptionAdapter): void {
    debugPrintMethod("a1QQGeneratedPoliticalNewsJSONScriptQQHasExceptionInTheResultArrayAPITheNewsAPIComV1NewsTop");
    // Request write "ExceptionAdapter" in the file
}

function a2QQGeneratedPoliticalNewsJSONScriptQQHasExceptionInTheResultArrayLanguage(exceptionAdapter: ExceptionAdapter): void {
    debugPrintMethod("a2QQGeneratedPoliticalNewsJSONScriptQQHasExceptionInTheResultArrayLanguage");
    // Request write "ExceptionAdapter" in the file
}

generatedPoliticalNewsJSONScript();

