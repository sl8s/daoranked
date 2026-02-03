import dayjs from "dayjs";

class Algorithms {
    private constructor() {
    }
    
    public static getFormattedDateForPreviousDayFromMillisecondsAndTemplate(milliseconds: number, template: string): string {
        const previousDay: number = milliseconds - 86400000;
        return dayjs(previousDay).format(template); 
    }

    public static getArrayMapFromArrayArrayStringForEndpoints(arrayArrayString: Array<Array<string>>): Array<Record<string, any>> {
        if(arrayArrayString.length < 2) {
            return [];
        }
        arrayArrayString.length % 2 !== 0 
            ? arrayArrayString.splice((arrayArrayString.length - 1),1) 
            : null;
        const arrayMap = Array<Record<string,any>>();
        let index: number = 0;
        while(index < arrayArrayString.length) {
            let lengthByFirstItemArrayString = arrayArrayString[index].length;
            let lengthBySecondItemArrayString = arrayArrayString[index+1].length;
            if(lengthByFirstItemArrayString < 1 || 
                lengthBySecondItemArrayString < 1)
            {
                index += 2;
                continue;
            }
            lengthByFirstItemArrayString > lengthBySecondItemArrayString 
                ? Algorithms.deleteFromArrayAndDifference(arrayArrayString[index],lengthByFirstItemArrayString - lengthBySecondItemArrayString) 
                : null;
            lengthByFirstItemArrayString < lengthBySecondItemArrayString 
                ? Algorithms.deleteFromArrayAndDifference(arrayArrayString[index+1],lengthBySecondItemArrayString - lengthByFirstItemArrayString) 
                : null;
            const numberOfEndpoints: number = (arrayArrayString[index].length + arrayArrayString[index+1].length) / 2;
            let currentEndpoint: number = 0;
            while(currentEndpoint < numberOfEndpoints) {
                arrayMap.push({
                    "endpoint" : arrayArrayString[index][currentEndpoint],
                    "description" : arrayArrayString[index+1][currentEndpoint]
                });
                currentEndpoint++;
            }
            index += 2;
        }
        return arrayMap;
    }

    public static deleteFromArrayAndDifference(array: Array<any>, difference: number): void {
        if(array.length <= difference) {
            return;
        }
        let iteration: number = 0;
        while(iteration < difference) {
            array.splice(array.length - 1, 1);
            iteration++;
        }
    }

    public static isStatusCodeNotEqualsTwoHundredAndLengthByArrayMoreThanIteration(statusCode: number, lengthByArray: number, iteration: number): boolean {
        return statusCode !== 200 && (lengthByArray - 1) > iteration;
    }

    public static isStatusCodeNotEqualsTwoHundredAndLengthByArrayLessThanOrEqualIterationAndLengthByNewArrayLessThanOrEqualZero(statusCode: number, lengthByArray: number, iteration: number, lengthByNewArray: number): boolean {
        return statusCode !== 200 && (lengthByArray - 1) <= iteration && lengthByNewArray <= 0;
    }
}

export default Algorithms;