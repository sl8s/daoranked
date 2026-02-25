import { debugPrintMethod, ExceptionAdapter } from "smvp_typescript";
import APITheNewsAPIComV1NewsTopWrapperRepository from "../models/api_the_news_api_com_v1_news_top/wrappers_repositories/api_the_news_api_com_v1_news_top_wrapper_repository.js";
import CountryWrapperRepository from "../models/country/wrappers_repositories/country_wrapper_repository.js";
import DefaultPostgreSQLService from "../services/postgre_sql_service/default_postgre_sql_service.js";
import Algorithms from "../utilities/algorithms.js";
import LanguageWrapperRepository from "../models/language/wrappers_repositories/language_wrapper_repository.js";
import APIFreeDeeplComV2TranslateWrapperRepository from "../models/api_free_deepl_com_v2_translate/wrappers_repositories/api_free_deepl_com_v2_translate_wrapper_repository.js";
import ArrayAPIFreeDeeplComV2TranslateWrapper from "../models/api_free_deepl_com_v2_translate/wrappers/array_api_free_deepl_com_v2_translate_wrapper.js";
import APIFreeDeeplComV2TranslateWrapper from "../models/api_free_deepl_com_v2_translate/wrappers/api_free_deepl_com_v2_translate_wrapper.js";
import LocalizationWrapperRepository from "../models/localization/wrappers_repositories/localization_wrapper_repository.js";

async function getMapArrayMapFromAPIFreeDeeplComV2TranslateWrapperRepositoryAndArrayLanguageCodeByArrayLanguageAndArrayMapByDataByArrayAPITheNewsAPIComV1NewsTop(
    aPIFreeDeeplComV2TranslateWrapperRepository: APIFreeDeeplComV2TranslateWrapperRepository<APIFreeDeeplComV2TranslateWrapper,ArrayAPIFreeDeeplComV2TranslateWrapper>,
    arrayLanguageCodeByArrayLanguage: Array<string>,
    arrayMapByDataByArrayAPITheNewsAPIComV1NewsTop: Array<Record<string, any>>): Promise<Record<string, Array<Record<string, any>>>>
{
    const mapArrayMap: Record<string, Array<Record<string, any>>> = {};
    for(const itemLanguageCodeByArrayLanguage of arrayLanguageCodeByArrayLanguage) {
        const newArrayMapByDataByArrayAPITheNewsAPIComV1NewsTop: Array<Record<string, any>> = [];
        for(const itemMapByDataByArrayAPITheNewsAPIComV1NewsTop of arrayMapByDataByArrayAPITheNewsAPIComV1NewsTop) {
            if(itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["language"] === itemLanguageCodeByArrayLanguage) {
                newArrayMapByDataByArrayAPITheNewsAPIComV1NewsTop.push({
                    "uuid" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["uuid"],
                    "title" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["title"],
                    "description" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["description"],
                    "keywords" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["keywords"],
                    "snippet" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["snippet"],
                    "url" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["url"],
                    "image_url" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["image_url"],
                    "language" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["language"],
                    "published_at" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["published_at"],
                    "source" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["source"],
                    "categories" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["categories"],
                    "locale" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["locale"]
                });
                continue;
            }
            const resultAPIFreeDeeplComV2Translate = await aPIFreeDeeplComV2TranslateWrapperRepository.getAPIFreeDeeplComV2TranslateByLanguageCodeAndArrayStr(
                itemLanguageCodeByArrayLanguage,
                [
                    itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["title"],
                    itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["description"],
                    itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["keywords"],
                    itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["snippet"],
                    Algorithms.getStringFromArrayStrAndSeparator(itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["categories"], "||")
                ]);
            if(resultAPIFreeDeeplComV2Translate.exceptionAdapter.hasException()) {
                newArrayMapByDataByArrayAPITheNewsAPIComV1NewsTop.push({
                    "uuid" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["uuid"],
                    "title" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["title"],
                    "description" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["description"],
                    "keywords" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["keywords"],
                    "snippet" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["snippet"],
                    "url" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["url"],
                    "image_url" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["image_url"],
                    "language" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["language"],
                    "published_at" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["published_at"],
                    "source" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["source"],
                    "categories" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["categories"],
                    "locale" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["locale"]
                });
                continue;
            }
            const aPIFreeDeeplComV2Translate = resultAPIFreeDeeplComV2Translate.data!.fromMap();
            const arrayMapByTranslationsByAPIFreeDeeplComV2Translate = aPIFreeDeeplComV2Translate.translations.toArrayMap();
            newArrayMapByDataByArrayAPITheNewsAPIComV1NewsTop.push({
                "uuid" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["uuid"],
                "title" : arrayMapByTranslationsByAPIFreeDeeplComV2Translate.length >= 1
                    ? arrayMapByTranslationsByAPIFreeDeeplComV2Translate[0]["text"]
                    : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["title"],
                "description" : arrayMapByTranslationsByAPIFreeDeeplComV2Translate.length >= 2
                    ? arrayMapByTranslationsByAPIFreeDeeplComV2Translate[1]["text"]
                    : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["description"],
                "keywords" : arrayMapByTranslationsByAPIFreeDeeplComV2Translate.length >= 3
                    ? arrayMapByTranslationsByAPIFreeDeeplComV2Translate[2]["text"]
                    : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["keywords"],
                "snippet" : arrayMapByTranslationsByAPIFreeDeeplComV2Translate.length >= 4
                    ? arrayMapByTranslationsByAPIFreeDeeplComV2Translate[3]["text"] 
                    : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["snippet"],
                "url" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["url"],
                "image_url" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["image_url"],
                "language" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["language"],
                "published_at" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["published_at"],
                "source" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["source"],
                "categories" : arrayMapByTranslationsByAPIFreeDeeplComV2Translate.length >= 5
                    ? arrayMapByTranslationsByAPIFreeDeeplComV2Translate[4]["text"].split("||")
                    : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["categories"],
                "locale" : itemMapByDataByArrayAPITheNewsAPIComV1NewsTop["locale"]
            });
        }
        mapArrayMap[itemLanguageCodeByArrayLanguage] = newArrayMapByDataByArrayAPITheNewsAPIComV1NewsTop;
    }
    return mapArrayMap;
}

async function generatedPoliticalNewsJSONScript(): Promise<void> {
    const countryWrapperRepository = new CountryWrapperRepository(DefaultPostgreSQLService.instance);
    const aPITheNewsAPIComV1NewsTopWrapperRepository = new APITheNewsAPIComV1NewsTopWrapperRepository();
    const languageWrapperRepository = new LanguageWrapperRepository(DefaultPostgreSQLService.instance);
    const aPIFreeDeeplComV2TranslateWrapperRepository = new APIFreeDeeplComV2TranslateWrapperRepository();
    const localizationWrapperRepository = new LocalizationWrapperRepository(DefaultPostgreSQLService.instance);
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
    const arrayLanguage = resultArrayLanguage.data!.fromArrayMap();
    const resultArrayLocalization = await localizationWrapperRepository.getArrayLocalizationFromJSONFile();
    const hasExceptionInTheResultArrayLocalization = resultArrayLocalization.exceptionAdapter.hasException();
    if(hasExceptionInTheResultArrayLocalization) {
        a3QQGeneratedPoliticalNewsJSONScriptQQHasExceptionInTheResultArrayLocalization(resultArrayLocalization.exceptionAdapter);
        return;
    }
    const arrayLocalization = resultArrayLocalization.data!.fromArrayMap();
    const arrayMapByDataByArrayAPITheNewsAPIComV1NewsTop = arrayAPITheNewsAPIComV1NewsTop.getArrayMapByData();
    const arrayLanguageCodeByArrayLanguage = arrayLanguage.getArrayLanguageCode();
    const resultMapArrayMap = await getMapArrayMapFromAPIFreeDeeplComV2TranslateWrapperRepositoryAndArrayLanguageCodeByArrayLanguageAndArrayMapByDataByArrayAPITheNewsAPIComV1NewsTop(
        aPIFreeDeeplComV2TranslateWrapperRepository,
        arrayLanguageCodeByArrayLanguage,
        arrayMapByDataByArrayAPITheNewsAPIComV1NewsTop);
    // Write unit test method "Algorithms.getMapMapFromArrayMapByArrayLanguageAndMapMapByArrayLocalizationAndPublishedAtAndArrayLocaleCodeAndMapArrayMap(arrayMapByArrayLanguage: Array<Record<string, any>>, mapMapByArrayLocalization: Record<string, Record<string, string>>, publishedAt: number, arrayLocaleCode: Array<string>, mapArrayMap: Record<string, Array<Record<string, any>>>)"
    // Call static method "Algorithms.getMapMapFromArrayMapByArrayLanguageAndMapMapByArrayLocalizationAndPublishedAtAndArrayLocaleCodeAndMapArrayMap(arrayMapByArrayLanguage: Array<Record<string, any>>, mapMapByArrayLocalization: Record<string, Record<string, string>>, publishedAt: number, arrayLocaleCode: Array<string>, mapArrayMap: Record<string, Array<Record<string, any>>>)"
    // Request write file from MapMap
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

function a3QQGeneratedPoliticalNewsJSONScriptQQHasExceptionInTheResultArrayLocalization(exceptionAdapter: ExceptionAdapter): void {
    debugPrintMethod("a3QQGeneratedPoliticalNewsJSONScriptQQHasExceptionInTheResultArrayLocalization");
    // Request write "ExceptionAdapter" in the file
}

generatedPoliticalNewsJSONScript();

