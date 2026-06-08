import { expect, test, describe } from "vitest"
import Algorithms from "../../src/utilities/algorithms.js";

describe("Algorithms", () => {
  test("getFormattedDateForPreviousDayFromMillisecondsAndTemplate(milliseconds: number, template: string)", () => {
    const milliseconds = 1770296326502;
    const formattedDateForPreviousDay: string = Algorithms.getFormattedDateForPreviousDayFromMillisecondsAndTemplate(milliseconds,"YYYY-MM-DD");
    expect(formattedDateForPreviousDay).toBe("2026-02-04");
  });

  test("getStringFromArrayStrAndSeparator(arrayStr: Array<string>, separator: string)", () => {
    // First
    expect(Algorithms.getStringFromArrayStrAndSeparator(["test"],"||")).toBe("test");
    // Second
    expect(Algorithms.getStringFromArrayStrAndSeparator(["test","tset"],"||")).toBe("test||tset");
  });

  test("getArrayMapFromArrayArrayStringForEndpoints(arrayArrayString: Array<Array<string>>)", () => {
    // First
    expect(Algorithms.getArrayMapFromArrayArrayStringForEndpoints([
      []
    ])).toStrictEqual([]);
    // Second
    expect(Algorithms.getArrayMapFromArrayArrayStringForEndpoints([
      [
        "/latest",
        "/de/latest"
      ],
      [
        "Description Endpoint Latest English",
        "Description Endpoint Latest Deutsch",
      ],
      [
        "/history",
        "/de/history"
      ],
    ])).toStrictEqual([
      {
        "endpoint" : "/latest",
        "description" : "Description Endpoint Latest English"
      },
      {
        "endpoint" : "/de/latest",
        "description" : "Description Endpoint Latest Deutsch"
      },
    ]);
    // Third
    expect(Algorithms.getArrayMapFromArrayArrayStringForEndpoints([
      [
      ],
      [
        "Description Endpoint Latest English",
      ],
    ])).toStrictEqual([]);
     // Fourth
    expect(Algorithms.getArrayMapFromArrayArrayStringForEndpoints([
      [
        "/latest",
      ],
      [
      ],
    ])).toStrictEqual([]);
    // Fifth
    expect(Algorithms.getArrayMapFromArrayArrayStringForEndpoints([
      [
        "/latest",
        "/de/latest",
        "/fr/latest"
      ],
      [
        "Description Endpoint Latest English",
      ],
    ])).toStrictEqual([
      {
        "endpoint" : "/latest",
        "description" : "Description Endpoint Latest English"
      }
    ]);
    // Sixth
    expect(Algorithms.getArrayMapFromArrayArrayStringForEndpoints([
      [
        "/latest",
      ],
      [
        "Description Endpoint Latest English",
        "Description Endpoint Latest Deutsch",
        "Description Endpoint Latest French",
      ],
    ])).toStrictEqual([
      {
        "endpoint" : "/latest",
        "description" : "Description Endpoint Latest English"
      },
    ]);
    // Seventh
    expect(Algorithms.getArrayMapFromArrayArrayStringForEndpoints([
      [
        "/latest",
        "/de/latest"
      ],
      [
        "Description Endpoint Latest English",
        "Description Endpoint Latest Deutsch"
      ],
      [
        "/history",
        "/de/history"
      ],
      [
        "Description Endpoint History English",
        "Description Endpoint History Deutsch"
      ],
    ])).toStrictEqual([
      {
        "endpoint" : "/latest",
        "description" : "Description Endpoint Latest English"
      },
      {
        "endpoint" : "/de/latest",
        "description" : "Description Endpoint Latest Deutsch"
      },
      {
        "endpoint" : "/history",
        "description" : "Description Endpoint History English"
      },
      {
        "endpoint" : "/de/history",
        "description" : "Description Endpoint History Deutsch"
      },
    ]);
  });

  test("deleteFromArrayAnyAndDifference(arrayAny: Array<any>, difference: number)", () => {
     // First
     const arrayString = new Array<string>("1", "2");
     Algorithms.deleteFromArrayAnyAndDifference(arrayString,2);
     expect(arrayString.length).toBe(2);
     // Second
     const arrayStringSecond = new Array<string>("1", "2", "3");
     Algorithms.deleteFromArrayAnyAndDifference(arrayStringSecond,2);
     expect(arrayStringSecond.length).toBe(1);
     expect(arrayStringSecond[0]).toBe("1");
  });

  test("isStatusCodeNotEqualsTwoHundredAndLengthByArrayMoreThanIteration(statusCode: number, lengthByArray: number, iteration: number)", () => {
    // First
    expect(Algorithms.isStatusCodeNotEqualsTwoHundredAndLengthByArrayMoreThanIteration(200,2,0)).toBe(false);
    // Second
    expect(Algorithms.isStatusCodeNotEqualsTwoHundredAndLengthByArrayMoreThanIteration(404,2,1)).toBe(false);
    // Third
    expect(Algorithms.isStatusCodeNotEqualsTwoHundredAndLengthByArrayMoreThanIteration(404,2,0)).toBe(true);
  });

  test("isStatusCodeNotEqualsTwoHundredAndLengthByArrayLessThanOrEqualIterationAndLengthByNewArrayLessThanOrEqualZero(statusCode: number, lengthByArray: number, iteration: number, lengthByNewArray: number)", () => {
    // First
    expect(Algorithms.isStatusCodeNotEqualsTwoHundredAndLengthByArrayLessThanOrEqualIterationAndLengthByNewArrayLessThanOrEqualZero(200,2,1,0)).toBe(false);
    // Second
    expect(Algorithms.isStatusCodeNotEqualsTwoHundredAndLengthByArrayLessThanOrEqualIterationAndLengthByNewArrayLessThanOrEqualZero(404,2,0,0)).toBe(false);
    // Third
    expect(Algorithms.isStatusCodeNotEqualsTwoHundredAndLengthByArrayLessThanOrEqualIterationAndLengthByNewArrayLessThanOrEqualZero(404,2,1,1)).toBe(false);
    // Fourth
    expect(Algorithms.isStatusCodeNotEqualsTwoHundredAndLengthByArrayLessThanOrEqualIterationAndLengthByNewArrayLessThanOrEqualZero(404,2,1,0)).toBe(true);
  });
});
