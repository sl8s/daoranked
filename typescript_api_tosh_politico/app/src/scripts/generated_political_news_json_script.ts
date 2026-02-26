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
import ArrayAPITheNewsAPIComV1NewsTopParameterData from "../models/api_the_news_api_com_v1_news_top_parameter_data/array_api_the_news_api_com_v1_news_top_parameter_data.js";
import APITheNewsAPIComV1NewsTopParameterData from "../models/api_the_news_api_com_v1_news_top_parameter_data/api_the_news_api_com_v1_news_top_parameter_data.js";

async function getMapArrayMapFromAPIFreeDeeplComV2TranslateWrapperRepositoryAndArrayLanguageCodeByArrayLanguageAndArrayAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop(
    aPIFreeDeeplComV2TranslateWrapperRepository: APIFreeDeeplComV2TranslateWrapperRepository<APIFreeDeeplComV2TranslateWrapper,ArrayAPIFreeDeeplComV2TranslateWrapper>,
    arrayLanguageCodeByArrayLanguage: Array<string>,
    arrayAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop: ArrayAPITheNewsAPIComV1NewsTopParameterData<APITheNewsAPIComV1NewsTopParameterData>): Promise<Record<string, Array<Record<string, any>>>>
{
    const mapArrayMap: Record<string, Array<Record<string, any>>> = {};
    for(const itemLanguageCodeByArrayLanguage of arrayLanguageCodeByArrayLanguage) {
        const arrayMap: Array<Record<string, any>> = [];
        for(const itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop of arrayAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.arrayModel) {
            if(itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.language === itemLanguageCodeByArrayLanguage) {
                arrayMap.push(itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.toMap());
                continue;
            }
            const resultAPIFreeDeeplComV2Translate = await aPIFreeDeeplComV2TranslateWrapperRepository.getAPIFreeDeeplComV2TranslateByLanguageCodeAndArrayStr(
                itemLanguageCodeByArrayLanguage,
                [
                    itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.title,
                    itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.description,
                    itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.keywords,
                    itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.snippet,
                    Algorithms.getStringFromArrayStrAndSeparator(itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.categories, "||")
                ]);
            if(resultAPIFreeDeeplComV2Translate.exceptionAdapter.hasException()) {
                arrayMap.push(itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.toMap());
                continue;
            }
            const aPIFreeDeeplComV2Translate = resultAPIFreeDeeplComV2Translate.data!.fromMap();
            const translationsByAPIFreeDeeplComV2Translate = aPIFreeDeeplComV2Translate.translations;
            arrayMap.push({
                "uuid" : itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.uuid,
                "title" : translationsByAPIFreeDeeplComV2Translate.arrayModel.length >= 1
                    ? translationsByAPIFreeDeeplComV2Translate.arrayModel[0].text
                    : itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.title,
                "description" : translationsByAPIFreeDeeplComV2Translate.arrayModel.length >= 2
                    ? translationsByAPIFreeDeeplComV2Translate.arrayModel[1].text
                    : itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.description,
                "keywords" : translationsByAPIFreeDeeplComV2Translate.arrayModel.length >= 3
                    ? translationsByAPIFreeDeeplComV2Translate.arrayModel[2].text
                    : itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.keywords,
                "snippet" : translationsByAPIFreeDeeplComV2Translate.arrayModel.length >= 4
                    ? translationsByAPIFreeDeeplComV2Translate.arrayModel[3].text
                    : itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.snippet,
                "url" : itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.url,
                "image_url" : itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.imageUrl,
                "language" : itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.language,
                "published_at" : itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.publishedAt,
                "source" : itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.source,
                "categories" : translationsByAPIFreeDeeplComV2Translate.arrayModel.length >= 5
                    ? translationsByAPIFreeDeeplComV2Translate.arrayModel[4].text.split("||")
                    : itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.categories,
                "locale" : itemAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop.locale
            });
        }
        mapArrayMap[itemLanguageCodeByArrayLanguage] = arrayMap;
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
    const arrayAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop = arrayAPITheNewsAPIComV1NewsTop.getArrayAPITheNewsAPIComV1NewsTopParameterData();
    const arrayLanguageCodeByArrayLanguage = arrayLanguage.getArrayLanguageCode();
    const resultMapArrayMap = await getMapArrayMapFromAPIFreeDeeplComV2TranslateWrapperRepositoryAndArrayLanguageCodeByArrayLanguageAndArrayAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop(
        aPIFreeDeeplComV2TranslateWrapperRepository,
        arrayLanguageCodeByArrayLanguage,
        arrayAPITheNewsAPIComV1NewsTopParameterDataByArrayAPITheNewsAPIComV1NewsTop);
    // Write unit test method "ArrayLanguage.getMapMapFromMapMapByArrayLocalizationAndPublishedAtAndArrayLocaleCodeByArrayCountryAndMapArrayMap(mapMapByArrayLocalization: Record<string, Record<string, string>>, publishedAt: number, arrayLocaleCodeByArrayCountry: Array<string>, mapArrayMap: Record<string, Array<Record<string, any>>>)"
    // Call static method "ArrayLanguage.getMapMapFromMapMapByArrayLocalizationAndPublishedAtAndArrayLocaleCodeByArrayCountryAndMapArrayMap(mapMapByArrayLocalization: Record<string, Record<string, string>>, publishedAt: number, arrayLocaleCodeByArrayCountry: Array<string>, mapArrayMap: Record<string, Array<Record<string, any>>>)"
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

