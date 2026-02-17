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
});