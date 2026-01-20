import express, { Request, Response } from "express";
import { ExceptionAdapter } from "smvp_typescript";
import packageJson from "../../package.json";
import LocalizationWrapperRepository from "../models/localization/wrappers_repositories/localization_wrapper_repository";
import DefaultPostgreSQLService from "../services/postgre_sql_service/default_postgre_sql_service";
import LanguageWrapperRepository from "../models/language/wrappers_repositories/language_wrapper_repository";
import LocalizationFromKeyByKeyIterator from "../models/localization/iterators/localization_from_key_by_key_iterator";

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
    const arrayLocalizationForJSONKeyDescriptionsProject = arrayLocalization.clone();
    arrayLocalizationForJSONKeyDescriptionsProject.sortUsingIterator(new LocalizationFromKeyByKeyIterator("description_project"));
    const arrayLanguage = resultArrayLanguage.data!.fromArrayMap();
    // iterator JSONKeyDescriptionsProject
    const arrayLocalizationForJSONKeyV1 = arrayLocalization?.clone();
    // iterator JSONKeyV1
    res.status(200).json({
        "app_version" : packageJson.version,
        "descriptions_project" : [
            "Receive political news from over 40 countries, without the author's subjective opinion, and draw your own conclusions.",
            "Erhalten Sie politische Nachrichten aus über 40 Ländern, ohne die subjektive Meinung des Autors, und ziehen Sie Ihre eigenen Schlüsse.",
            "Recevez des informations politiques provenant de plus de 40 pays, sans l'opinion subjective de l'auteur, et tirez vos propres conclusions.",
            "Получайте политические новости из более чем 40 стран, без субъективного мнения автора, и делайте собственные выводы.",
            "Отримуйте політичні новини з понад 40 країн без суб'єктивної думки автора та робіть власні висновки."
        ],
        "endpoints_versions" : [
            {
                "v1" : [
                    {
                        "endpoint" : "/v1/latest",
                        "description" : "Get the latest news, and on this site the latest news is the previous day. Example: Today is 01/15/2026, which means it will show news for 01/14/2026"
                    },
                    {
                        "endpoint" : "/v1/date/{date}",
                        "description" : "Get news for a specific date. Example: /01-14-2026, which means using the pattern /mm-dd-yyyy"
                    },
                    {
                        "endpoint" : "/v1/history",
                        "description" : "Get news for the last 7 days"
                    },
                    {
                        "endpoint" : "/v1/de/latest",
                        "description" : "Hier erhalten Sie die aktuellsten Nachrichten. Auf dieser Seite werden immer die Nachrichten vom Vortag angezeigt. Beispiel: Heute ist der 15.01.2026, daher werden die Nachrichten vom 14.01.2026 angezeigt."
                    },
                    {
                        "endpoint" : "/v1/de/date/{date}",
                        "description" : "Nachrichten für ein bestimmtes Datum abrufen. Beispiel: /01-14-2026, was dem Format /mm-dd-yyyy entspricht."
                    },
                    {
                        "endpoint" : "/v1/de/history",
                        "description" : "Nachrichten der letzten 7 Tage"
                    },
                    {
                        "endpoint" : "/v1/fr/latest",
                        "description" : "Consultez les dernières actualités. Sur ce site, les actualités affichées sont celles de la veille. Exemple: si nous sommes le 15/01/2026, les actualités affichées datent du 14/01/2026."
                    },
                    {
                        "endpoint" : "/v1/fr/date/{date}",
                        "description" : "Obtenez les actualités pour une date précise. Exemple : /01-14-2026, ce qui correspond au format /mm-dd-yyyy"
                    },
                    {
                        "endpoint" : "/v1/fr/history",
                        "description" : "Consultez les actualités des 7 derniers jours"
                    },
                    {
                        "endpoint" : "/v1/ru/latest",
                        "description" : "Получайте самые свежие новости, и на этом сайте самые свежие новости — это новости за предыдущий день. Например: сегодня 15.01.2026, а это значит, что будут показаны новости за 14.01.2026."
                    },
                    {
                        "endpoint" : "/v1/ru/date/{date}",
                        "description" : "Получайте новости за определённую дату. Например: /01-14-2026, что означает использование шаблона /мм-дд-гггг"
                    },
                    {
                        "endpoint" : "/v1/ru/history",
                        "description" : "Получите новости за последние 7 дней."
                    },
                    {
                        "endpoint" : "/v1/uk/latest",
                        "description" : "Отримуйте останні новини, а на цьому сайті останні новини – за попередній день. Наприклад: Сьогодні 15.01.2026, це означає, що будуть показані новини за 14.01.2026."
                    },
                    {
                        "endpoint" : "/v1/uk/date/{date}",
                        "description" : "Отримувати новини за певну дату. Приклад: /01-14-2026, що означає використання шаблону /mm-dd-yyyy"
                    },
                    {
                        "endpoint" : "/v1/uk/history",
                        "description" : "Отримуйте новини за останні 7 днів"
                    }
                ]
            },
        ],
    });
}

function a0QQHomeRouterQQHasExceptionInTheResultArrayLocalization(exceptionAdapter: ExceptionAdapter, res: Response): void {
    res.status(503).json({
        "error" : exceptionAdapter.getKey()
    });
}

function a1QQHomeRouterQQHasExceptionInTheResultArrayLanguage(exceptionAdapter: ExceptionAdapter, res: Response): void {
    res.status(503).json({
        "error" : exceptionAdapter.getKey()
    });
}

router.get("/", homeRouter);

export default router;