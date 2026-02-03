import express, { Request, Response } from "express";
import { debugPrintMethod, ExceptionAdapter } from "smvp_typescript";
import packageJson from "../../package.json";
import LocalizationWrapperRepository from "../models/localization/wrappers_repositories/localization_wrapper_repository";
import DefaultPostgreSQLService from "../services/postgre_sql_service/default_postgre_sql_service";
import LanguageWrapperRepository from "../models/language/wrappers_repositories/language_wrapper_repository";
import Algorithms from "../utilities/algorithms";

const router = express.Router();

async function homeRouter(_req: Request, res: Response): Promise<void> {
    const localizationWrapperRepository = new LocalizationWrapperRepository(DefaultPostgreSQLService.instance);
    const languageWrapperRepository = new LanguageWrapperRepository(DefaultPostgreSQLService.instance);
    const resultArrayLocalization = await localizationWrapperRepository.getArrayLocalizationFromPostgreSQLServiceByArrayKeys([
        "description_project",
        "endpoint_v1_latest",
        "endpoint_description_v1_latest",
        "endpoint_v1_date",
        "endpoint_description_v1_date",
        "endpoint_v1_history",
        "endpoint_description_v1_history"
    ]);
    const hasExceptionInTheResultArrayLocalization = resultArrayLocalization.exceptionAdapter.hasException();
    if(hasExceptionInTheResultArrayLocalization) {
        a0QQHomeRouterQQHasExceptionInTheResultArrayLocalization(resultArrayLocalization.exceptionAdapter, res);
        return;
    }
    const resultArrayLanguage = await languageWrapperRepository.getArrayLanguageFromPostgreSQLServiceWhereSortedByLanguageCode();
    const hasExceptionInTheResultArrayLanguage = resultArrayLanguage.exceptionAdapter.hasException();
    if(hasExceptionInTheResultArrayLanguage) {
        a1QQHomeRouterQQHasExceptionInTheResultArrayLanguage(resultArrayLanguage.exceptionAdapter, res);
        return;
    }
    const arrayLocalization = resultArrayLocalization.data!.fromArrayMap();
    const arrayLanguage = resultArrayLanguage.data!.fromArrayMap();
    arrayLocalization.sortFromArrayLanguageIdByLanguageId(arrayLanguage.getArrayId());
    const arrayLocalizationForJSONKeyDescriptionProject = arrayLocalization.clone();
    arrayLocalizationForJSONKeyDescriptionProject.sortFromKeyByKey("description_project");
    const arrayLocalizationForJSONKeyEndpointV1Latest = arrayLocalization.clone();
    arrayLocalizationForJSONKeyEndpointV1Latest.sortFromKeyByKey("endpoint_v1_latest");
    const arrayLocalizationForJSONKeyEndpointDescriptionV1Latest = arrayLocalization.clone();
    arrayLocalizationForJSONKeyEndpointDescriptionV1Latest.sortFromKeyByKey("endpoint_description_v1_latest");
    const arrayLocalizationForJSONKeyEndpointV1Date = arrayLocalization.clone();
    arrayLocalizationForJSONKeyEndpointV1Date.sortFromKeyByKey("endpoint_v1_date");
    const arrayLocalizationForJSONKeyEndpointDescriptionV1Date = arrayLocalization.clone();
    arrayLocalizationForJSONKeyEndpointDescriptionV1Date.sortFromKeyByKey("endpoint_description_v1_date");
    const arrayLocalizationForJSONKeyEndpointV1History = arrayLocalization.clone();
    arrayLocalizationForJSONKeyEndpointV1History.sortFromKeyByKey("endpoint_v1_history");
    const arrayLocalizationForJSONKeyEndpointDescriptionV1History = arrayLocalization.clone();
    arrayLocalizationForJSONKeyEndpointDescriptionV1History.sortFromKeyByKey("endpoint_description_v1_history");
    const arrayMapForEndpointsV1 = Algorithms.getArrayMapFromArrayArrayStringForEndpoints([
        arrayLocalizationForJSONKeyEndpointV1Latest.getArrayValue(),
        arrayLocalizationForJSONKeyEndpointDescriptionV1Latest.getArrayValue(),
        arrayLocalizationForJSONKeyEndpointV1Date.getArrayValue(),
        arrayLocalizationForJSONKeyEndpointDescriptionV1Date.getArrayValue(),
        arrayLocalizationForJSONKeyEndpointV1History.getArrayValue(),
        arrayLocalizationForJSONKeyEndpointDescriptionV1History.getArrayValue()]);
    res.status(200).json({
        "app_version" : packageJson.version,
        "descriptions_project" : arrayLocalizationForJSONKeyDescriptionProject.getArrayValue(),
        "endpoints_versions" : [
            {
                "v1" : arrayMapForEndpointsV1
            }
        ]
    });
}

function a0QQHomeRouterQQHasExceptionInTheResultArrayLocalization(exceptionAdapter: ExceptionAdapter, res: Response): void {
    debugPrintMethod("a0QQHomeRouterQQHasExceptionInTheResultArrayLocalization");
    res.status(503).json({
        "error" : exceptionAdapter.getKey()
    });
}

function a1QQHomeRouterQQHasExceptionInTheResultArrayLanguage(exceptionAdapter: ExceptionAdapter, res: Response): void {
    debugPrintMethod("a1QQHomeRouterQQHasExceptionInTheResultArrayLanguage");
    res.status(503).json({
        "error" : exceptionAdapter.getKey()
    });
}

router.get("/", homeRouter);

export default router;