import { expect, test, describe } from "vitest"
import Algorithms from "../../src/utilities/algorithms.js";

describe("Algorithms", () => {
  test("getFormattedDateForPreviousDayFromMillisecondsAndTemplate(milliseconds: number, template: string)", () => {
    const milliseconds = Date.now();
    const templateYYYYMMDD: string = Algorithms.getFormattedDateForPreviousDayFromMillisecondsAndTemplate(milliseconds,"YYYY-MM-DD");
    expect(templateYYYYMMDD.split("-").length).toBe(3);
    expect(isNaN(Number(templateYYYYMMDD.split("-")[0]))).toBe(false);
    expect(isNaN(Number(templateYYYYMMDD.split("-")[1]))).toBe(false);
    expect(isNaN(Number(templateYYYYMMDD.split("-")[2]))).toBe(false);
    const templateDMMMMYYYY: string = Algorithms.getFormattedDateForPreviousDayFromMillisecondsAndTemplate(milliseconds,"D MMMM YYYY");
    expect(templateDMMMMYYYY.split(" ").length).toBe(3);
    expect(isNaN(Number(templateDMMMMYYYY.split(" ")[0]))).toBe(false);
    expect(isNaN(Number(templateDMMMMYYYY.split(" ")[1]))).toBe(true);
    expect(isNaN(Number(templateDMMMMYYYY.split(" ")[2]))).toBe(false);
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

  test("deleteFromArrayAndDifference(array: Array<any>, difference: number)", () => {
     // First
     const arrayFirst = new Array<string>("1", "2");
     Algorithms.deleteFromArrayAndDifference(arrayFirst,2);
     expect(arrayFirst.length).toBe(2);
     // Second
     const arraySecond = new Array<string>("1", "2", "3");
     Algorithms.deleteFromArrayAndDifference(arraySecond,2);
     expect(arraySecond.length).toBe(1);
     expect(arraySecond[0]).toBe("1");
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
