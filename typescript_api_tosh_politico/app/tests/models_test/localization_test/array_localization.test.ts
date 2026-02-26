import { expect, test, describe } from "vitest";
import ArrayLocalization from "../../../src/models/localization/array_localization.js";
import Localization from "../../../src/models/localization/localization.js";

describe("ArrayLocalization", () => {
  test("getArrayValue()", () => {
    const arrayLocalization = new ArrayLocalization([
        new Localization("de1dcfe1-2da6-4e2b-959b-95794c6af99b", "b7f4d776-a2ce-4572-ba07-1b4bc5f4c583", "title", "Title")
    ]);
    expect(arrayLocalization.getArrayValue()).toStrictEqual(["Title"]);
  });
  test("getMapMap()", () => {
    // First
    const arrayLocalization = new ArrayLocalization([
      new Localization("de1dcfe1-2da6-4e2b-959b-95794c6af99b", "b7f4d776-a2ce-4572-ba07-1b4bc5f4c583", "title", "Title"),
      new Localization("2f527a68-3547-4b65-9c73-4b8e0df3059f", "b7f4d776-a2ce-4572-ba07-1b4bc5f4c583", "description", "Description"),
      new Localization("40b1aeb5-0308-4075-a8eb-45cb6c011e5a", "b7f4d776-a2ce-4572-ba07-1b4bc5f4c583", "keywords", "Keywords"),
    ]);
    expect(arrayLocalization.getMapMap()).toStrictEqual({
      "b7f4d776-a2ce-4572-ba07-1b4bc5f4c583" : {
        "title" : "Title",
        "description" : "Description",
        "keywords" : "Keywords"
      }
    });
    // Second
    const arrayLocalizationSecond = new ArrayLocalization([
      new Localization("de1dcfe1-2da6-4e2b-959b-95794c6af99b", "b7f4d776-a2ce-4572-ba07-1b4bc5f4c583", "title", "Title"),
      new Localization("00b369cc-d5e0-4be0-ac41-9905ffffce39", "a6cbda7b-d05d-4677-8f18-a0d84ee8dc16", "title", "Titel"),
      new Localization("2f527a68-3547-4b65-9c73-4b8e0df3059f", "b7f4d776-a2ce-4572-ba07-1b4bc5f4c583", "description", "Description"),
      new Localization("40b1aeb5-0308-4075-a8eb-45cb6c011e5a", "b7f4d776-a2ce-4572-ba07-1b4bc5f4c583", "keywords", "Keywords"),
      new Localization("fedabd06-049f-418d-acaf-b81758bc018c", "a6cbda7b-d05d-4677-8f18-a0d84ee8dc16", "description", "Beschreibung"),
      new Localization("9e844783-9d2d-4a44-b209-197141f1670d", "a6cbda7b-d05d-4677-8f18-a0d84ee8dc16", "keywords", "Schlüsselwörter"),
    ]);
    expect(arrayLocalizationSecond.getMapMap()).toStrictEqual({
      "b7f4d776-a2ce-4572-ba07-1b4bc5f4c583" : {
        "title" : "Title",
        "description" : "Description",
        "keywords" : "Keywords"
      },
      "a6cbda7b-d05d-4677-8f18-a0d84ee8dc16" : {
        "title" : "Titel",
        "description" : "Beschreibung",
        "keywords" : "Schlüsselwörter"
      }
    });
  });
  test("sortFromArrayLanguageIdByLanguageId(arrayLanguageId: Array<string>)", () => {
    // First
    const arrayLocalization = new ArrayLocalization([]);
    expect(arrayLocalization.arrayModel.length).toBe(0);
    arrayLocalization.sortFromArrayLanguageIdByLanguageId([
        "b7f4d776-a2ce-4572-ba07-1b4bc5f4c583"
    ]);
    expect(arrayLocalization.arrayModel.length).toBe(0);
    // Second
    const arrayLocalizationSecond = new ArrayLocalization([
        new Localization("de1dcfe1-2da6-4e2b-959b-95794c6af99b", "30c5f797-3d6c-45ab-8756-e05bf5da8fc6", "title", "Title"),
        new Localization("2f527a68-3547-4b65-9c73-4b8e0df3059f", "b7f4d776-a2ce-4572-ba07-1b4bc5f4c583", "qw", "Deutsch"),
        new Localization("40b1aeb5-0308-4075-a8eb-45cb6c011e5a", "abe6974f-a6ae-4772-8253-69cdb5d11879", "description", "Description"),
    ]);
    expect(arrayLocalizationSecond.arrayModel.length).toBe(3);
    arrayLocalizationSecond.sortFromArrayLanguageIdByLanguageId([]);
    expect(arrayLocalizationSecond.arrayModel.length).toBe(3);
    // Third
    const arrayLocalizationThird = new ArrayLocalization([
        new Localization("de1dcfe1-2da6-4e2b-959b-95794c6af99b", "30c5f797-3d6c-45ab-8756-e05bf5da8fc6", "title", "Title"),
        new Localization("2f527a68-3547-4b65-9c73-4b8e0df3059f", "b7f4d776-a2ce-4572-ba07-1b4bc5f4c583", "qw", "Deutsch"),
        new Localization("40b1aeb5-0308-4075-a8eb-45cb6c011e5a", "abe6974f-a6ae-4772-8253-69cdb5d11879", "description", "Description"),
        new Localization("480f3ea8-4443-4930-a88c-61eb020c15db", "3f8153cd-e1f5-41e9-9608-30b5ac10a5da", "qw", "English"),
        new Localization("47939003-09ce-424c-9d83-097bc9902131", "b7f4d776-a2ce-4572-ba07-1b4bc5f4c583", "ert", "Deutsch"),
        new Localization("18b4f3ec-91ab-4351-83f3-5b4f0b11e696", "3f8153cd-e1f5-41e9-9608-30b5ac10a5da", "er", "English")
    ]);
    expect(arrayLocalizationThird.arrayModel.length).toBe(6);
    arrayLocalizationThird.sortFromArrayLanguageIdByLanguageId([
        "b7f4d776-a2ce-4572-ba07-1b4bc5f4c583",
        "30c5f797-3d6c-45ab-8756-e05bf5da8fc6",
        "3f8153cd-e1f5-41e9-9608-30b5ac10a5da"
    ]);
    expect(arrayLocalizationThird.arrayModel.length).toBe(5);
  });
  test("sortFromKeyByKey(key: string)", () => {
    // First
    const arrayLocalization = new ArrayLocalization([]);
    expect(arrayLocalization.arrayModel.length).toBe(0);
    arrayLocalization.sortFromKeyByKey("title");
    expect(arrayLocalization.arrayModel.length).toBe(0);
    // Second
    const arrayLocalizationSecond = new ArrayLocalization([
        new Localization("de1dcfe1-2da6-4e2b-959b-95794c6af99b", "30c5f797-3d6c-45ab-8756-e05bf5da8fc6", "title", "English"),
        new Localization("2f527a68-3547-4b65-9c73-4b8e0df3059f", "b7f4d776-a2ce-4572-ba07-1b4bc5f4c583", "qw", "Deutsch"),
        new Localization("c8dcf60c-59ad-4260-8347-1e7fe0d2cc79", "8a3e6c5c-625e-43ac-b6b7-bf4d60ffffbc", "title", "French"),
        new Localization("40b1aeb5-0308-4075-a8eb-45cb6c011e5a", "abe6974f-a6ae-4772-8253-69cdb5d11879", "description", "Description"),
        new Localization("b67c37b6-6d92-436c-8a70-4ab33f6f5149", "b7f4d776-a2ce-4572-ba07-1b4bc5f4c583", "title", "Deutsch"),
    ]);
    expect(arrayLocalizationSecond.arrayModel.length).toBe(5);
    arrayLocalizationSecond.sortFromKeyByKey("title");
    expect(arrayLocalizationSecond.arrayModel.length).toBe(3);
  });
});
  