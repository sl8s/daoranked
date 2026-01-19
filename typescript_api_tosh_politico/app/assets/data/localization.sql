/* published_at */
INSERT INTO localization (language_id, key, value)
SELECT id, 'published_at', 'Published in' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'published_at', 'Veröffentlicht in' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'published_at', 'Publié dans' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'published_at', 'Опубликовано в' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'published_at', 'Опубліковано в' FROM language WHERE language_code = 'uk';

/* title */
INSERT INTO localization (language_id, key, value)
SELECT id, 'title', 'Title' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'title', 'Titel' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'title', 'Titre' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'title', 'Заголовок' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'title', 'Назва' FROM language WHERE language_code = 'uk';

/* description */
INSERT INTO localization (language_id, key, value)
SELECT id, 'description', 'Description' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'description', 'Beschreibung' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'description', 'Description' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'description', 'Описание' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'description', 'Опис' FROM language WHERE language_code = 'uk';

/* keywords */
INSERT INTO localization (language_id, key, value)
SELECT id, 'keywords', 'Keywords' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'keywords', 'Schlüsselwörter' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'keywords', 'Mots-clés' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'keywords', 'Ключевые слова' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'keywords', 'Ключові слова' FROM language WHERE language_code = 'uk';

/* snippet */
INSERT INTO localization (language_id, key, value)
SELECT id, 'snippet', 'Snippet' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'snippet', 'Ausschnitt' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'snippet', 'Fragment' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'snippet', 'Фрагмент' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'snippet', 'Фрагмент' FROM language WHERE language_code = 'uk';

/* url */
INSERT INTO localization (language_id, key, value)
SELECT id, 'url', 'URL-address' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'url', 'URL-Adresse' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'url', 'Adresse URL' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'url', 'URL-адрес' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'url', 'URL-адреса' FROM language WHERE language_code = 'uk';

/* image_url */
INSERT INTO localization (language_id, key, value)
SELECT id, 'image_url', 'Image URL' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'image_url', 'Bild-URL' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'image_url', 'URL de l image' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'image_url', 'URL изображения' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'image_url', 'URL-адреса зображення' FROM language WHERE language_code = 'uk';

/* source */
INSERT INTO localization (language_id, key, value)
SELECT id, 'source', 'Source' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'source', 'Quelle' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'source', 'Source' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'source', 'Источник' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'source', 'Джерело' FROM language WHERE language_code = 'uk';

/* description_project */
INSERT INTO localization (language_id, key, value)
SELECT id, 'description_project', 'Receive political news from over 40 countries, without the authors subjective opinion, and draw your own conclusions.' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'description_project', 'Erhalten Sie politische Nachrichten aus über 40 Ländern, ohne die subjektive Meinung des Autors, und ziehen Sie Ihre eigenen Schlüsse.' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'description_project', 'Recevez des informations politiques provenant de plus de 40 pays, sans l opinion subjective de l auteur, et tirez vos propres conclusions.' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'description_project', 'Получайте политические новости из более чем 40 стран, без субъективного мнения автора, и делайте собственные выводы.' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'description_project', 'Отримуйте політичні новини з понад 40 країн без субєктивної думки автора та робіть власні висновки.' FROM language WHERE language_code = 'uk';

/* endpoint_v1_latest */
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_v1_latest', '/v1/latest' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_v1_latest', '/v1/de/latest' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_v1_latest', '/v1/fr/latest' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_v1_latest', '/v1/ru/latest' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_v1_latest', '/v1/uk/latest' FROM language WHERE language_code = 'uk';

/* endpoint_description_v1_latest */
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_description_v1_latest', 'Get the latest news, and on this site the latest news is the previous day. Example: Today is 01/15/2026, which means it will show news for 01/14/2026' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_description_v1_latest', 'Hier erhalten Sie die aktuellsten Nachrichten. Auf dieser Seite werden immer die Nachrichten vom Vortag angezeigt. Beispiel: Heute ist der 15.01.2026, daher werden die Nachrichten vom 14.01.2026 angezeigt.' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_description_v1_latest', 'Consultez les dernières actualités. Sur ce site, les actualités affichées sont celles de la veille. Exemple: si nous sommes le 15/01/2026, les actualités affichées datent du 14/01/2026.' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_description_v1_latest', 'Получайте самые свежие новости, и на этом сайте самые свежие новости — это новости за предыдущий день. Например: сегодня 15.01.2026, а это значит, что будут показаны новости за 14.01.2026.' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_description_v1_latest', 'Отримуйте останні новини, а на цьому сайті останні новини – за попередній день. Наприклад: Сьогодні 15.01.2026, це означає, що будуть показані новини за 14.01.2026.' FROM language WHERE language_code = 'uk';

/* endpoint_v1_date */
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_v1_date', '/v1/date/{date}' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_v1_date', '/v1/de/date/{date}' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_v1_date', '/v1/fr/date/{date}' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_v1_date', '/v1/ru/date/{date}' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_v1_date', '/v1/uk/date/{date}' FROM language WHERE language_code = 'uk';

/* endpoint_description_v1_date */
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_description_v1_date', 'Get news for a specific date. Example: /01-14-2026, which means using the pattern /mm-dd-yyyy' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_description_v1_date', 'Nachrichten für ein bestimmtes Datum abrufen. Beispiel: /01-14-2026, was dem Format /mm-dd-yyyy entspricht.' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_description_v1_date', 'Obtenez les actualités pour une date précise. Exemple : /01-14-2026, ce qui correspond au format /mm-dd-yyyy' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_description_v1_date', 'Получайте новости за определённую дату. Например: /01-14-2026, что означает использование шаблона /мм-дд-гггг' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_description_v1_date', 'Отримувати новини за певну дату. Приклад: /01-14-2026, що означає використання шаблону /mm-dd-yyyy' FROM language WHERE language_code = 'uk';

/* endpoint_v1_history */
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_v1_history', '/v1/history' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_v1_history', '/v1/de/history' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_v1_history', '/v1/fr/history' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_v1_history', '/v1/ru/history' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_v1_history', '/v1/uk/history' FROM language WHERE language_code = 'uk';

/* endpoint_description_v1_history */
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_description_v1_history', 'Get news for the last 7 days' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_description_v1_history', 'Nachrichten der letzten 7 Tage' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_description_v1_history', 'Consultez les actualités des 7 derniers jours' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_description_v1_history', 'Получите новости за последние 7 дней.' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'endpoint_description_v1_history', 'Отримуйте новини за останні 7 днів' FROM language WHERE language_code = 'uk';

/* locale_code_us */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_us', 'United States of America' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_us', 'Vereinigte Staaten von Amerika' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_us', 'les états-unis d Amérique' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_us', 'Соединенные Штаты Америки' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_us', 'Сполучені Штати Америки' FROM language WHERE language_code = 'uk';

/* locale_code_ar */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ar', 'Argentina' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ar', 'Argentinien' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ar', 'Argentine' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ar', 'Аргентина' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ar', 'Аргентина' FROM language WHERE language_code = 'uk';

/* locale_code_am */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_am', 'Armenia' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_am', 'Armenien' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_am', 'Arménie' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_am', 'Армения' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_am', 'Вірменія' FROM language WHERE language_code = 'uk';

/* locale_code_au */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_au', 'Australia' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_au', 'Australien' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_au', 'Australie' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_au', 'Австралия' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_au', 'Австралія' FROM language WHERE language_code = 'uk';

/* locale_code_at */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_at', 'Austria' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_at', 'Österreich' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_at', 'Autriche' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_at', 'Австрия' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_at', 'Австрія' FROM language WHERE language_code = 'uk';

/* locale_code_by */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_by', 'Belarus' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_by', 'Weißrussland' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_by', 'Biélorussie' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_by', 'Беларусь' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_by', 'Білорусь' FROM language WHERE language_code = 'uk';

/* locale_code_be */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_be', 'Belgium' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_be', 'Belgien' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_be', 'Belgique' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_be', 'Бельгия' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_be', 'Бельгія' FROM language WHERE language_code = 'uk';

/* locale_code_bo */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_bo', 'Bolivia' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_bo', 'Bolivien' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_bo', 'Bolivie' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_bo', 'Боливия' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_bo', 'Болівія' FROM language WHERE language_code = 'uk';

/* locale_code_br */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_br', 'Brazil' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_br', 'Brasilien' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_br', 'Brésil' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_br', 'Бразилия' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_br', 'Бразилія' FROM language WHERE language_code = 'uk';

/* locale_code_bg */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_bg', 'Bulgaria' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_bg', 'Bulgarien' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_bg', 'Bulgarie' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_bg', 'Болгария' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_bg', 'Болгарія' FROM language WHERE language_code = 'uk';

/* locale_code_ca */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ca', 'Canada' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ca', 'Kanada' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ca', 'Canada' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ca', 'Канада' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ca', 'Канада' FROM language WHERE language_code = 'uk';

/* locale_code_cl */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_cl', 'Chile' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_cl', 'Chile' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_cl', 'Chili' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_cl', 'Чили' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_cl', 'Чилі' FROM language WHERE language_code = 'uk';

/* locale_code_cn */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_cn', 'China' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_cn', 'China' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_cn', 'Chine' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_cn', 'Китай' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_cn', 'Китай' FROM language WHERE language_code = 'uk';

/* locale_code_co */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_co', 'Colombia' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_co', 'Kolumbien' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_co', 'Colombie' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_co', 'Колумбия' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_co', 'Колумбія' FROM language WHERE language_code = 'uk';

/* locale_code_hr */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_hr', 'Croatia' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_hr', 'Kroatien' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_hr', 'Croatie' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_hr', 'Хорватия' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_hr', 'Хорватія' FROM language WHERE language_code = 'uk';

/* locale_code_cz */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_cz', 'Czechia' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_cz', 'Tschechien' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_cz', 'Tchéquie' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_cz', 'Чехия' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_cz', 'Чехія' FROM language WHERE language_code = 'uk';

/* locale_code_ec */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ec', 'Ecuador' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ec', 'Ecuador' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ec', 'Équateur' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ec', 'Эквадор' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ec', 'Еквадор' FROM language WHERE language_code = 'uk';

/* locale_code_eg */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_eg', 'Egypt' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_eg', 'Ägypten' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_eg', 'Egypte' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_eg', 'Египет' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_eg', 'Єгипет' FROM language WHERE language_code = 'uk';

/* locale_code_fr */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_fr', 'France' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_fr', 'Frankreich' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_fr', 'France' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_fr', 'Франция' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_fr', 'Франція' FROM language WHERE language_code = 'uk';

/* locale_code_de */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_de', 'Germany' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_de', 'Deutschland' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_de', 'Allemagne' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_de', 'Германия' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_de', 'Німеччина' FROM language WHERE language_code = 'uk';

/* locale_code_gr */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_gr', 'Greece' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_gr', 'Griechenland' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_gr', 'Grèce' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_gr', 'Греция' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_gr', 'Греція' FROM language WHERE language_code = 'uk';

/* locale_code_hn */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_hn', 'Honduras' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_hn', 'Honduras' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_hn', 'Honduras' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_hn', 'Гондурас' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_hn', 'Гондурас' FROM language WHERE language_code = 'uk';

/* locale_code_hk */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_hk', 'Hong Kong' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_hk', 'Hongkong' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_hk', 'Hong Kong' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_hk', 'Гонконг' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_hk', 'Гонконг' FROM language WHERE language_code = 'uk';

/* locale_code_in */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_in', 'India' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_in', 'Indien' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_in', 'Inde' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_in', 'Индия' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_in', 'Індія' FROM language WHERE language_code = 'uk';

/* locale_code_id */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_id', 'Indonesia' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_id', 'Indonesien' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_id', 'Indonésie' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_id', 'Индонезия' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_id', 'Індонезія' FROM language WHERE language_code = 'uk';

/* locale_code_ir */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ir', 'Iran' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ir', 'Iran' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ir', 'L Iran' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ir', 'Иран' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ir', 'Іран' FROM language WHERE language_code = 'uk';

/* locale_code_ie */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ie', 'Ireland' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ie', 'Irland' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ie', 'Irlande' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ie', 'Ирландия' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ie', 'Ірландія' FROM language WHERE language_code = 'uk';

/* locale_code_il */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_il', 'Israel' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_il', 'Israel' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_il', 'Israël' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_il', 'Израиль' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_il', 'Ізраїль' FROM language WHERE language_code = 'uk';

/* locale_code_it */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_it', 'Italy' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_it', 'Italien' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_it', 'Italie' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_it', 'Италия' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_it', 'Італія' FROM language WHERE language_code = 'uk';

/* locale_code_jp */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_jp', 'Japan' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_jp', 'Japan' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_jp', 'Japon' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_jp', 'Япония' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_jp', 'Японія' FROM language WHERE language_code = 'uk';

/* locale_code_kr */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_kr', 'Korea' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_kr', 'Korea' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_kr', 'Corée' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_kr', 'Корея' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_kr', 'Корея' FROM language WHERE language_code = 'uk';

/* locale_code_mx */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_mx', 'Mexico' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_mx', 'Mexiko' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_mx', 'Mexique' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_mx', 'Мексика' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_mx', 'Мексика' FROM language WHERE language_code = 'uk';

/* locale_code_nl */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_nl', 'Netherlands' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_nl', 'Niederlande' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_nl', 'Pays-Bas' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_nl', 'Нидерланды' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_nl', 'Нідерланди' FROM language WHERE language_code = 'uk';

/* locale_code_nz */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_nz', 'New Zealand' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_nz', 'Neuseeland' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_nz', 'Nouvelle-Zélande' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_nz', 'Новая Зеландия' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_nz', 'Нова Зеландія' FROM language WHERE language_code = 'uk';

/* locale_code_ni */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ni', 'Nicaragua' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ni', 'Nicaragua' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ni', 'Nicaragua' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ni', 'Никарагуа' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ni', 'Нікарагуа' FROM language WHERE language_code = 'uk';

/* locale_code_pk */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pk', 'Pakistan' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pk', 'Pakistan' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pk', 'Pakistan' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pk', 'Пакистан' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pk', 'Пакистан' FROM language WHERE language_code = 'uk';

/* locale_code_pa */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pa', 'Panama' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pa', 'Panama' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pa', 'Panama' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pa', 'Панама' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pa', 'Панама' FROM language WHERE language_code = 'uk';

/* locale_code_pe */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pe', 'Peru' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pe', 'Peru' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pe', 'Pérou' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pe', 'Перу' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pe', 'Перу' FROM language WHERE language_code = 'uk';

/* locale_code_pl */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pl', 'Poland' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pl', 'Polen' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pl', 'Pologne' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pl', 'Польша' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pl', 'Польща' FROM language WHERE language_code = 'uk';

/* locale_code_pt */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pt', 'Portugal' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pt', 'Portugal' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pt', 'Portugal' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pt', 'Португалия' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_pt', 'Португалія' FROM language WHERE language_code = 'uk';

/* locale_code_qa */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_qa', 'Qatar' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_qa', 'Katar' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_qa', 'Qatar' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_qa', 'Катар' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_qa', 'Катар' FROM language WHERE language_code = 'uk';

/* locale_code_ro */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ro', 'Romania' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ro', 'Rumänien' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ro', 'Roumanie' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ro', 'Румыния' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ro', 'Румунія' FROM language WHERE language_code = 'uk';

/* locale_code_ru */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ru', 'Russia' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ru', 'Russland' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ru', 'Russie' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ru', 'Россия' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ru', 'Росія' FROM language WHERE language_code = 'uk';

/* locale_code_sa */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_sa', 'Saudi Arabia' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_sa', 'Saudi-Arabien' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_sa', 'Arabie Saoudite' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_sa', 'Саудовская Аравия' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_sa', 'Саудівська Аравія' FROM language WHERE language_code = 'uk';

/* locale_code_za */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_za', 'South Africa' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_za', 'Südafrika' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_za', 'Afrique du Sud' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_za', 'ЮАР' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_za', 'Південна Африка' FROM language WHERE language_code = 'uk';

/* locale_code_es */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_es', 'Spain' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_es', 'Spanien' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_es', 'Espagne' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_es', 'Испания' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_es', 'Іспанія' FROM language WHERE language_code = 'uk';

/* locale_code_ch */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ch', 'Switzerland' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ch', 'Schweiz' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ch', 'Suisse' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ch', 'Швейцария' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ch', 'Швейцарія' FROM language WHERE language_code = 'uk';

/* locale_code_sy */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_sy', 'Syria' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_sy', 'Syrien' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_sy', 'Syrie' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_sy', 'Сирия' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_sy', 'Сирія' FROM language WHERE language_code = 'uk';

/* locale_code_tw */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_tw', 'Taiwan' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_tw', 'Taiwan' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_tw', 'Taïwan' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_tw', 'Тайвань' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_tw', 'Тайвань' FROM language WHERE language_code = 'uk';

/* locale_code_th */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_th', 'Thailand' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_th', 'Thailand' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_th', 'Thaïlande' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_th', 'Таиланд' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_th', 'Таїланд' FROM language WHERE language_code = 'uk';

/* locale_code_tr */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_tr', 'Turkey' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_tr', 'Truthahn' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_tr', 'Turquie' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_tr', 'Турция' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_tr', 'Туреччина' FROM language WHERE language_code = 'uk';

/* locale_code_ua */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ua', 'Ukraine' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ua', 'Ukraine' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ua', 'Ukraine' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ua', 'Украина' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ua', 'Україна' FROM language WHERE language_code = 'uk';

/* locale_code_gb */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_gb', 'United Kingdom' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_gb', 'Vereinigtes Königreich' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_gb', 'Royaume-Uni' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_gb', 'Великобритания' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_gb', 'Велика Британія' FROM language WHERE language_code = 'uk';

/* locale_code_uy */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_uy', 'Uruguay' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_uy', 'Uruguay' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_uy', 'Uruguay' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_uy', 'Уругвай' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_uy', 'Уругвай' FROM language WHERE language_code = 'uk';

/* locale_code_ve */
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ve', 'Venezuela' FROM language WHERE language_code = 'en';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ve', 'Venezuela' FROM language WHERE language_code = 'de';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ve', 'Venezuela' FROM language WHERE language_code = 'fr';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ve', 'Венесуэла' FROM language WHERE language_code = 'ru';
INSERT INTO localization (language_id, key, value)
SELECT id, 'locale_code_ve', 'Венесуела' FROM language WHERE language_code = 'uk';