import dayjs from "dayjs";

class Algorithms {
    private constructor() {
    }
    
    public static getFormattedDateForPreviousDayFromMillisecondsAndTemplate(milliseconds: number, template: string): string {
        const previousDay: number = milliseconds - 86400000;
        return dayjs(previousDay).format(template); 
    }

    public static getStringFromArrayStrAndSeparator(arrayStr: Array<string>, separator: string): string {
        let str = "";
        for(let i = 0; i < arrayStr.length; i++) {
            const itemStr = arrayStr[i];
            if((arrayStr.length - 1) <= i) {
                str += itemStr;
                break;
            }
            str += itemStr + separator;
        }
        return str;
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

    public static getMapMapFromArrayMapByArrayLanguageAndArrayMapByArrayLocalizationAndPublishedAtAndArrayLocaleCodeAndMapArrayMap(arrayMapByArrayLanguage: Array<Record<string, any>>, arrayMapByArrayLocalization: Array<Record<string, any>>, publishedAt: number, arrayLocaleCode: Array<string>, mapArrayMap: Record<string, Array<Record<string, any>>>): Record<string, Record<string, any>> {
        const mapMap: Record<string, Record<string, any>> = {};
        for(const itemMapByArrayLanguage of arrayMapByArrayLanguage) {
            const mapWithLocalization: Record<string, string> = {};
            let iterationForArrayMapByArrayLocalization: number = 0;
            while(iterationForArrayMapByArrayLocalization < arrayMapByArrayLocalization.length) {
                const itemMapByArrayLocalization = arrayMapByArrayLocalization[iterationForArrayMapByArrayLocalization];
                if(itemMapByArrayLocalization["language_id"] !== itemMapByArrayLanguage["id"]) {
                    iterationForArrayMapByArrayLocalization++;
                    continue;
                }
                mapWithLocalization[itemMapByArrayLocalization["key"]] = itemMapByArrayLocalization["value"];
                arrayMapByArrayLocalization.splice(iterationForArrayMapByArrayLocalization, 1);
            }
            mapMap[itemMapByArrayLanguage["language_code"]][mapWithLocalization["published_at"]] = Algorithms.getFormattedDateForPreviousDayFromMillisecondsAndTemplate(publishedAt, "D MMMM YYYY");
            const arrayMapByMapArrayMap: Array<Record<string, any>> = mapArrayMap[itemMapByArrayLanguage["language_code"]];
            for(const itemLocaleCode of arrayLocaleCode) {
                const newArrayMap: Array<Record<string,any>> = [];
                for(const itemMapByMapArrayMap of arrayMapByMapArrayMap) {
                    if(itemMapByMapArrayMap["locale"] !== itemLocaleCode) {
                        continue;
                    }
                    newArrayMap.push({
                        [mapWithLocalization["title"]] : itemMapByMapArrayMap["title"],
                        [mapWithLocalization["description"]] : itemMapByMapArrayMap["description"],
                        [mapWithLocalization["keywords"]] : itemMapByMapArrayMap["keywords"],
                        [mapWithLocalization["snippet"]] : itemMapByMapArrayMap["snippet"],
                        [mapWithLocalization["url"]] : itemMapByMapArrayMap["url"],
                        [mapWithLocalization["image_url"]] : itemMapByMapArrayMap["image_url"],
                        [mapWithLocalization["published_at"]] : itemMapByMapArrayMap["published_at"],
                        [mapWithLocalization["source"]] : itemMapByMapArrayMap["source"],
                        [mapWithLocalization["categories"]] : itemMapByMapArrayMap["categories"]
                    });
                }
                mapMap[itemMapByArrayLanguage["language_code"]][mapWithLocalization["locale_code_" + itemLocaleCode]] = newArrayMap;
            }
        }
        return mapMap;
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