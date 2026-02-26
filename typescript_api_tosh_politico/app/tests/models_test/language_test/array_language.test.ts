import { expect, test, describe } from "vitest";
import ArrayLanguage from "../../../src/models/language/array_language.js";
import Language from "../../../src/models/language/language.js";

describe("ArrayLanguage", () => {
  test("getArrayId()", () => {
    const arrayLanguage = new ArrayLanguage([
      new Language("b7f4d776-a2ce-4572-ba07-1b4bc5f4c583", "English", "en")
    ]);
    expect(arrayLanguage.getArrayId()).toStrictEqual(["b7f4d776-a2ce-4572-ba07-1b4bc5f4c583"]);
  });

  test("getArrayLanguageCode()", () => {
    const arrayLanguage = new ArrayLanguage([
      new Language("b7f4d776-a2ce-4572-ba07-1b4bc5f4c583", "English", "en")
    ]);
    expect(arrayLanguage.getArrayLanguageCode()).toStrictEqual(["en"]);
  });

  test("getMapMapFromMapMapByArrayLocalizationAndPublishedOnAndArrayLocaleCodeByArrayCountryAndMapArrayMap(mapMapByArrayLocalization: Record<string, Record<string, string>>, publishedOn: string, arrayLocaleCodeByArrayCountry: Array<string>, mapArrayMap: Record<string, Array<Record<string, any>>>)", () => {
    // First
    const arrayLanguage = new ArrayLanguage([
      new Language("c94cb4e0-034b-4dc4-b92d-9638ffa2fae2", "English", "en"),
      new Language("2138fdbb-c4fc-47ed-870d-f01c5a698d04", "Русский", "ru")
    ]);
    const mapMapByArrayLocalization: Record<string, Record<string, string>> = {
      "c94cb4e0-034b-4dc4-b92d-9638ffa2fae2" : {
        "id" : "Identifier",
        "language" : "Language",
        "published_at" : "Published in",
        "title" : "Title",
        "description" : "Description",
        "keywords" : "Keywords",
        "snippet" : "Snippet",
        "url" : "URL-address",
        "image_url" : "Image URL",
        "source" : "Source",
        "categories" : "Categories",
        "locale_code_us" : "United States of America",
        "locale_code_ar" : "Argentina",
        "locale_code_ru" : "Russia"
      },
      "2138fdbb-c4fc-47ed-870d-f01c5a698d04" : {
        "id" : "Идентификатор",
        "language" : "Язык",
        "published_at" : "Опубликовано в",
        "title" : "Заголовок",
        "description" : "Описание",
        "keywords" : "Ключевые слова",
        "snippet" : "Фрагмент",
        "url" : "URL-адрес",
        "image_url" : "URL изображения",
        "source" : "Источник",
        "categories" : "Категории",
        "locale_code_us" : "Соединенные Штаты Америки",
        "locale_code_ar" : "Аргентина",
        "locale_code_ru" : "Россия"
      }
    };
    const arrayLocaleCodeByArrayCountry: Array<string> = [
      "ar"
    ];
    const mapArrayMap: Record<string, Array<Record<string, any>>> = {
      "en" : [
        {
          "uuid" : "c3f71676-270b-4d34-a242-627c5a7aaa96",
          "title" : "Title Trump",
          "description" : "Description Trump",
          "keywords" : "Keywords Trump",
          "snippet" : "Snippet Trump",
          "url" : "https://example.com",
          "image_url" : "https://example.com",
          "language" : "en",
          "published_at" : "2026-02-04",
          "source" : "example.com",
          "categories" : ["general", "politics"],
          "locale" : "us"
        },
        {
          "uuid" : "bc0d2cb0-968f-472b-9aaf-7f36c0d836d9",
          "title" : "Title2 Trump",
          "description" : "Description2 Trump",
          "keywords" : "Keywords2 Trump",
          "snippet" : "Snippet2 Trump",
          "url" : "https://example.com",
          "image_url" : "https://example.com",
          "language" : "en",
          "published_at" : "2026-02-04",
          "source" : "example.com",
          "categories" : ["general", "politics"],
          "locale" : "us"
        },
        {
          "uuid" : "f3991f8d-0727-412d-bf5d-09253353ee96",
          "title" : "Title Putin",
          "description" : "Description Putin",
          "keywords" : "Keywords Putin",
          "snippet" : "Snippet Putin",
          "url" : "https://example.com",
          "image_url" : "https://example.com",
          "language" : "ru",
          "published_at" : "2026-02-04",
          "source" : "example.com",
          "categories" : ["general", "politics"],
          "locale" : "ru"
        }
      ],
      "ru" : [
        {
          "uuid" : "c3f71676-270b-4d34-a242-627c5a7aaa96",
          "title" : "Титул Трамп",
          "description" : "Описание Трампа",
          "keywords" : "Ключевые слова Трамп",
          "snippet" : "Фрагмент Трампа",
          "url" : "https://example.com",
          "image_url" : "https://example.com",
          "language" : "en",
          "published_at" : "2026-02-04",
          "source" : "example.com",
          "categories" : ["общий", "политика"],
          "locale" : "us"
        },
        {
          "uuid" : "bc0d2cb0-968f-472b-9aaf-7f36c0d836d9",
          "title" : "Титул 2 Трамп",
          "description" : "Описание 2 Трампа",
          "keywords" : "Ключевые слова 2 Трамп",
          "snippet" : "Фрагмент 2 Трампа",
          "url" : "https://example.com",
          "image_url" : "https://example.com",
          "language" : "en",
          "published_at" : "2026-02-04",
          "source" : "example.com",
          "categories" : ["общий", "политика"],
          "locale" : "us"
        },
        {
          "uuid" : "f3991f8d-0727-412d-bf5d-09253353ee96",
          "title" : "Титул Путин",
          "description" : "Описание Путина",
          "keywords" : "Ключевые слова Путин",
          "snippet" : "Фрагмент Путина",
          "url" : "https://example.com",
          "image_url" : "https://example.com",
          "language" : "ru",
          "published_at" : "2026-02-04",
          "source" : "example.com",
          "categories" : ["общий", "политика"],
          "locale" : "ru"
        }
      ]
    };
    expect(arrayLanguage.getMapMapFromMapMapByArrayLocalizationAndPublishedOnAndArrayLocaleCodeByArrayCountryAndMapArrayMap(mapMapByArrayLocalization, "4 February 2026", arrayLocaleCodeByArrayCountry, mapArrayMap)).toStrictEqual({
      "en" : {
        "Language" : "English",
        "Published in" : "4 February 2026",
        "Argentina" : []
      },
      "ru" : {
        "Язык" : "Русский",
        "Опубликовано в" : "4 February 2026",
        "Аргентина" : []
      }
    });
    // Second
    const arrayLanguageSecond = new ArrayLanguage([
      new Language("c94cb4e0-034b-4dc4-b92d-9638ffa2fae2", "English", "en"),
      new Language("2138fdbb-c4fc-47ed-870d-f01c5a698d04", "Русский", "ru")
    ]);
    const mapMapByArrayLocalizationSecond: Record<string, Record<string, string>> = {
      "c94cb4e0-034b-4dc4-b92d-9638ffa2fae2" : {
        "id" : "Identifier",
        "language" : "Language",
        "published_at" : "Published in",
        "title" : "Title",
        "description" : "Description",
        "keywords" : "Keywords",
        "snippet" : "Snippet",
        "url" : "URL-address",
        "image_url" : "Image URL",
        "source" : "Source",
        "categories" : "Categories",
        "locale_code_us" : "United States of America",
        "locale_code_ar" : "Argentina",
        "locale_code_ru" : "Russia"
      },
      "2138fdbb-c4fc-47ed-870d-f01c5a698d04" : {
        "id" : "Идентификатор",
        "language" : "Язык",
        "published_at" : "Опубликовано в",
        "title" : "Заголовок",
        "description" : "Описание",
        "keywords" : "Ключевые слова",
        "snippet" : "Фрагмент",
        "url" : "URL-адрес",
        "image_url" : "URL изображения",
        "source" : "Источник",
        "categories" : "Категории",
        "locale_code_us" : "Соединенные Штаты Америки",
        "locale_code_ar" : "Аргентина",
        "locale_code_ru" : "Россия"
      }
    };
    const arrayLocaleCodeByArrayCountrySecond: Array<string> = [
      "us",
      "ar",
      "ru"
    ];
    const mapArrayMapSecond: Record<string, Array<Record<string, any>>> = {
      "en" : [
        {
          "uuid" : "c3f71676-270b-4d34-a242-627c5a7aaa96",
          "title" : "Title Trump",
          "description" : "Description Trump",
          "keywords" : "Keywords Trump",
          "snippet" : "Snippet Trump",
          "url" : "https://example.com",
          "image_url" : "https://example.com",
          "language" : "en",
          "published_at" : "2026-02-04",
          "source" : "example.com",
          "categories" : ["general", "politics"],
          "locale" : "us"
        },
        {
          "uuid" : "bc0d2cb0-968f-472b-9aaf-7f36c0d836d9",
          "title" : "Title2 Trump",
          "description" : "Description2 Trump",
          "keywords" : "Keywords2 Trump",
          "snippet" : "Snippet2 Trump",
          "url" : "https://example.com",
          "image_url" : "https://example.com",
          "language" : "en",
          "published_at" : "2026-02-04",
          "source" : "example.com",
          "categories" : ["general", "politics"],
          "locale" : "us"
        },
        {
          "uuid" : "f3991f8d-0727-412d-bf5d-09253353ee96",
          "title" : "Title Putin",
          "description" : "Description Putin",
          "keywords" : "Keywords Putin",
          "snippet" : "Snippet Putin",
          "url" : "https://example.com",
          "image_url" : "https://example.com",
          "language" : "ru",
          "published_at" : "2026-02-04",
          "source" : "example.com",
          "categories" : ["general", "politics"],
          "locale" : "ru"
        }
      ],
      "ru" : [
        {
          "uuid" : "c3f71676-270b-4d34-a242-627c5a7aaa96",
          "title" : "Титул Трамп",
          "description" : "Описание Трампа",
          "keywords" : "Ключевые слова Трамп",
          "snippet" : "Фрагмент Трампа",
          "url" : "https://example.com",
          "image_url" : "https://example.com",
          "language" : "en",
          "published_at" : "2026-02-04",
          "source" : "example.com",
          "categories" : ["общий", "политика"],
          "locale" : "us"
        },
        {
          "uuid" : "bc0d2cb0-968f-472b-9aaf-7f36c0d836d9",
          "title" : "Титул 2 Трамп",
          "description" : "Описание 2 Трампа",
          "keywords" : "Ключевые слова 2 Трамп",
          "snippet" : "Фрагмент 2 Трампа",
          "url" : "https://example.com",
          "image_url" : "https://example.com",
          "language" : "en",
          "published_at" : "2026-02-04",
          "source" : "example.com",
          "categories" : ["общий", "политика"],
          "locale" : "us"
        },
        {
          "uuid" : "f3991f8d-0727-412d-bf5d-09253353ee96",
          "title" : "Титул Путин",
          "description" : "Описание Путина",
          "keywords" : "Ключевые слова Путин",
          "snippet" : "Фрагмент Путина",
          "url" : "https://example.com",
          "image_url" : "https://example.com",
          "language" : "ru",
          "published_at" : "2026-02-04",
          "source" : "example.com",
          "categories" : ["общий", "политика"],
          "locale" : "ru"
        }
      ]
    };
    expect(arrayLanguageSecond.getMapMapFromMapMapByArrayLocalizationAndPublishedOnAndArrayLocaleCodeByArrayCountryAndMapArrayMap(mapMapByArrayLocalizationSecond, "4 February 2026", arrayLocaleCodeByArrayCountrySecond, mapArrayMapSecond)).toStrictEqual({
      "en" : {
        "Language" : "English",
        "Published in" : "4 February 2026",
        "United States of America" : [
          {
            "Identifier" : "c3f71676-270b-4d34-a242-627c5a7aaa96",
            "Title" : "Title Trump",
            "Description" : "Description Trump",
            "Keywords" : "Keywords Trump",
            "Snippet" : "Snippet Trump",
            "URL-address" : "https://example.com",
            "Image URL" : "https://example.com",
            "Published in" : "2026-02-04",
            "Source" : "example.com",
            "Categories" : ["general", "politics"]
          },
          {
            "Identifier" : "bc0d2cb0-968f-472b-9aaf-7f36c0d836d9",
            "Title" : "Title2 Trump",
            "Description" : "Description2 Trump",
            "Keywords" : "Keywords2 Trump",
            "Snippet" : "Snippet2 Trump",
            "URL-address" : "https://example.com",
            "Image URL" : "https://example.com",
            "Published in" : "2026-02-04",
            "Source" : "example.com",
            "Categories" : ["general", "politics"]
          }
        ],
        "Argentina" : [],
        "Russia" : [
          {
            "Identifier" : "f3991f8d-0727-412d-bf5d-09253353ee96",
            "Title" : "Title Putin",
            "Description" : "Description Putin",
            "Keywords" : "Keywords Putin",
            "Snippet" : "Snippet Putin",
            "URL-address" : "https://example.com",
            "Image URL" : "https://example.com",
            "Published in" : "2026-02-04",
            "Source" : "example.com",
            "Categories" : ["general", "politics"]
          },
        ]
      },
      "ru" : {
        "Язык" : "Русский",
        "Опубликовано в" : "4 February 2026",
        "Соединенные Штаты Америки" : [
          {
            "Идентификатор" : "c3f71676-270b-4d34-a242-627c5a7aaa96",
            "Заголовок" : "Титул Трамп",
            "Описание" : "Описание Трампа",
            "Ключевые слова" : "Ключевые слова Трамп",
            "Фрагмент" : "Фрагмент Трампа",
            "URL-адрес" : "https://example.com",
            "URL изображения" : "https://example.com",
            "Опубликовано в" : "2026-02-04",
            "Источник" : "example.com",
            "Категории" : ["общий", "политика"]
          },
          {
            "Идентификатор" : "bc0d2cb0-968f-472b-9aaf-7f36c0d836d9",
            "Заголовок" : "Титул 2 Трамп",
            "Описание" : "Описание 2 Трампа",
            "Ключевые слова" : "Ключевые слова 2 Трамп",
            "Фрагмент" : "Фрагмент 2 Трампа",
            "URL-адрес" : "https://example.com",
            "URL изображения" : "https://example.com",
            "Опубликовано в" : "2026-02-04",
            "Источник" : "example.com",
            "Категории" : ["общий", "политика"]
          }
        ],
        "Аргентина" : [],
        "Россия" : [
          {
            "Идентификатор" : "f3991f8d-0727-412d-bf5d-09253353ee96",
            "Заголовок" : "Титул Путин",
            "Описание" : "Описание Путина",
            "Ключевые слова" : "Ключевые слова Путин",
            "Фрагмент" : "Фрагмент Путина",
            "URL-адрес" : "https://example.com",
            "URL изображения" : "https://example.com",
            "Опубликовано в" : "2026-02-04",
            "Источник" : "example.com",
            "Категории" : ["общий", "политика"]
          },
        ]
      }
    });
  });
});