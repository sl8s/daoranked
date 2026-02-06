import { describe, expect, test } from "vitest";
import APITheNewsAPIComV1NewsTop from "../../../src/models/api_the_news_api_com_v1_news_top/api_the_news_api_com_v1_news_top.js";
import ArrayAPITheNewsAPIComV1NewsTop from "../../../src/models/api_the_news_api_com_v1_news_top/array_api_the_news_api_com_v1_news_top.js";
import APITheNewsAPIComV1NewsTopParameterData from "../../../src/models/api_the_news_api_com_v1_news_top_parameter_data/api_the_news_api_com_v1_news_top_parameter_data.js";
import ArrayAPITheNewsAPIComV1NewsTopParameterData from "../../../src/models/api_the_news_api_com_v1_news_top_parameter_data/array_api_the_news_api_com_v1_news_top_parameter_data.js";
import APITheNewsAPIComV1NewsTopParameterMeta from "../../../src/models/api_the_news_api_com_v1_news_top_parameter_meta/api_the_news_api_com_v1_news_top_parameter_meta.js";

describe("ArrayAPITheNewsAPIComV1NewsTop", () => {
    test("getArrayMapByData()", () => {
        const arrayAPITheNewsAPIComV1NewsTop = new ArrayAPITheNewsAPIComV1NewsTop([
            new APITheNewsAPIComV1NewsTop(
                new APITheNewsAPIComV1NewsTopParameterMeta(2,2,3,1),
                new ArrayAPITheNewsAPIComV1NewsTopParameterData([
                    new APITheNewsAPIComV1NewsTopParameterData(
                        "68ada2a7-44ff-4e08-a040-02712be93367", 
                        "Title",
                        "Description",
                        "Keywords", 
                        "Snippet",
                        "Url",
                        "ImageUrl",
                        "Language",
                        "PublishedAt",
                        "Source", 
                        ["general", "politics"], 
                        "us"),
                    new APITheNewsAPIComV1NewsTopParameterData(
                        "332e27e9-ded4-4a98-8e0b-302f93e291aa", 
                        "Title",
                        "Description",
                        "Keywords", 
                        "Snippet",
                        "Url",
                        "ImageUrl",
                        "Language",
                        "PublishedAt",
                        "Source", 
                        ["general", "politics"], 
                        "us")
                ])
            ),
            new APITheNewsAPIComV1NewsTop(
                new APITheNewsAPIComV1NewsTopParameterMeta(2,2,3,1),
                new ArrayAPITheNewsAPIComV1NewsTopParameterData([
                    new APITheNewsAPIComV1NewsTopParameterData(
                        "c9f98dc6-3b5f-4431-96c8-cb6d0b68ab57",
                        "Title",
                        "Description",
                        "Keywords", 
                        "Snippet",
                        "Url",
                        "ImageUrl",
                        "Language",
                        "PublishedAt",
                        "Source", 
                        ["general", "politics"], 
                        "ru"),
                    new APITheNewsAPIComV1NewsTopParameterData(
                        "282a75f4-0680-4558-ad84-8cd8fc506649", 
                        "Title",
                        "Description",
                        "Keywords", 
                        "Snippet",
                        "Url",
                        "ImageUrl",
                        "Language",
                        "PublishedAt",
                        "Source", 
                        ["general", "politics"], 
                        "ru")
                ])
            )
        ]);
        expect(arrayAPITheNewsAPIComV1NewsTop.getArrayMapByData()).toStrictEqual([
            {
                "uuid" : "68ada2a7-44ff-4e08-a040-02712be93367",
                "title" : "Title",
                "description" : "Description",
                "keywords" : "Keywords",
                "snippet" : "Snippet",
                "url" : "Url",
                "image_url" : "ImageUrl",
                "language" : "Language",
                "published_at" : "PublishedAt",
                "source" : "Source",
                "categories" : ["general", "politics"],
                "locale" : "us"
            },
            {
                "uuid" : "332e27e9-ded4-4a98-8e0b-302f93e291aa",
                "title" : "Title",
                "description" : "Description",
                "keywords" : "Keywords",
                "snippet" : "Snippet",
                "url" : "Url",
                "image_url" : "ImageUrl",
                "language" : "Language",
                "published_at" : "PublishedAt",
                "source" : "Source",
                "categories" : ["general", "politics"],
                "locale" : "us"
            },
            {
                "uuid" : "c9f98dc6-3b5f-4431-96c8-cb6d0b68ab57",
                "title" : "Title",
                "description" : "Description",
                "keywords" : "Keywords",
                "snippet" : "Snippet",
                "url" : "Url",
                "image_url" : "ImageUrl",
                "language" : "Language",
                "published_at" : "PublishedAt",
                "source" : "Source",
                "categories" : ["general", "politics"],
                "locale" : "ru"
            },
            {
                "uuid" : "282a75f4-0680-4558-ad84-8cd8fc506649",
                "title" : "Title",
                "description" : "Description",
                "keywords" : "Keywords",
                "snippet" : "Snippet",
                "url" : "Url",
                "image_url" : "ImageUrl",
                "language" : "Language",
                "published_at" : "PublishedAt",
                "source" : "Source",
                "categories" : ["general", "politics"],
                "locale" : "ru"
            }
        ]);
    });
});