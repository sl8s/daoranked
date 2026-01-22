class Algorithms {
    private constructor() {
    }

    public static getArrayMapFromArrayArrayStringForEndpoints(arrayArrayString: Array<Array<string>>): Array<Record<string, any>> {
        if(arrayArrayString.length < 2) {
            return [];
        }
        const arrayMap = Array<Record<string,any>>();
        let index: number = 0;
        while(index < arrayArrayString.length) {
            const endpointIntegrity =  arrayArrayString[index].length + arrayArrayString[index+1].length;
            if(endpointIntegrity < 2 || endpointIntegrity % 2 !== 0) {
                continue;
            }
            const numberOfEndpoints: number = endpointIntegrity / 2;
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
}

export default Algorithms;