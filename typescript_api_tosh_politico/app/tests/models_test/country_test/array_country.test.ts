import { expect, test, describe } from "vitest";
import ArrayCountry from "../../../src/models/country/array_country.js";
import Country from "../../../src/models/country/country.js";

describe("ArrayCountry", () => {
  test("getArrayLocaleCode()", () => {
    const arrayCountry = new ArrayCountry([
      new Country("3e4d903f-7ec0-4c5d-ba4c-767eee2dc401", "United States of America", "us")
    ]);
    expect(arrayCountry.getArrayLocaleCode()).toStrictEqual(["us"]);
  });
});