import { BaseModelWrapperRepository, EnumGuilty, LocalException, NetworkException, ResultArrayModelWrapper } from "smvp_typescript";
import APITheNewsAPIComV1NewsTopWrapper from "../wrappers/api_the_news_api_com_v1_news_top_wrapper.js";
import ArrayAPITheNewsAPIComV1NewsTopWrapper from "../wrappers/array_api_the_news_api_com_v1_news_top_wrapper.js";
import Algorithms from "../../../utilities/algorithms.js";

class APITheNewsAPIComV1NewsTopWrapperRepository<T extends APITheNewsAPIComV1NewsTopWrapper, Y extends ArrayAPITheNewsAPIComV1NewsTopWrapper> extends BaseModelWrapperRepository {
    public constructor() {
        super();
    }

    public override dispose(): void {
    }

    public async getArrayAPITheNewsAPIComV1NewsTopByPublishedOnAndArrayLocaleCode(publishedOn: string, arrayLocaleCode: Array<string>): Promise<ResultArrayModelWrapper<Y>> {
        try {
            const arrayMap: Array<Record<string,any>> = [];
            for(let i = 0; i < arrayLocaleCode.length; i++) {
                const itemLocaleCode = arrayLocaleCode[i];
                const response = await fetch(`https://api.thenewsapi.com/v1/news/top
                    ?api_token=${process.env.TOKEN_FROM_API_THENEWSAPI_COM}
                    &categories=politics&exclude_categories=science,sports,business,health,entertainment,tech,food,travel
                    &published_on=${publishedOn}
                    &locale=${itemLocaleCode}`,
                {
                    method: "GET"
                });
                if(Algorithms.isStatusCodeNotEqualsTwoHundredAndLengthByArrayMoreThanIteration(
                    response.status,
                    arrayLocaleCode.length,
                    i))
                {
                    continue;
                }
                if(Algorithms.isStatusCodeNotEqualsTwoHundredAndLengthByArrayLessThanOrEqualIterationAndLengthByNewArrayLessThanOrEqualZero(
                    response.status,
                    arrayLocaleCode.length,
                    i,
                    arrayMap.length))
                {
                    throw NetworkException.fromSourceAndKeyAndStatusCode(
                        "APITheNewsAPIComV1NewsTopWrapperRepository",
                        response.status.toString(),
                        response.status);
                }
                const responseJson = await response.json();
                const responseMap = new Map(Object.entries(responseJson));
                const meta = this.getSafeValue<Map<string,any>>(responseMap, "meta", new Map());
                const found = this.getSafeValue<number>(meta, "found", -1);
                const returned = this.getSafeValue<number>(meta, "returned", -1);
                const limit = this.getSafeValue<number>(meta, "limit", -1);
                const page = this.getSafeValue<number>(meta, "page", -1);
                const data = this.getSafeValue<Array<Map<string,any>>>(responseMap, "data", []);
                const newData: Array<Record<string,any>> = [];
                for(const itemData of data) {
                    newData.push({
                        "uuid" : this.getSafeValue<string>(itemData, "uuid", ""),
                        "title" : this.getSafeValue<string>(itemData, "title", ""),
                        "description" : this.getSafeValue<string>(itemData, "description", ""),
                        "keywords" : this.getSafeValue<string>(itemData, "keywords", ""),
                        "snippet" : this.getSafeValue<string>(itemData, "snippet", ""),
                        "url" : this.getSafeValue<string>(itemData, "url", ""),
                        "image_url" : this.getSafeValue<string>(itemData, "image_url", ""),
                        "language" : this.getSafeValue<string>(itemData, "language", ""),
                        "published_at" : this.getSafeValue<string>(itemData, "published_at", ""),
                        "source" : this.getSafeValue<string>(itemData, "source", ""),
                        "categories" : this.getSafeValue<Array<string>>(itemData, "categories", []),
                        "locale" : this.getSafeValue<string>(itemData, "locale", "")
                    });
                }
                const map: Record<string,any> = {
                    "meta" : {
                        "found" : found,
                        "returned" : returned,
                        "limit" : limit,
                        "page" : page
                    },
                    "data" : newData
                };
                arrayMap.push(map);
            }
            return ResultArrayModelWrapper.success(new ArrayAPITheNewsAPIComV1NewsTopWrapper(arrayMap) as Y);
        } catch(exception: any) {
            if(exception instanceof NetworkException) {
                return ResultArrayModelWrapper.exception(exception);
            }
            return ResultArrayModelWrapper.exception(new LocalException(
                "APITheNewsAPIComV1NewsTopWrapperRepository",
                "unknown",
                EnumGuilty.device,
                exception.toString()));
        }
    }
}

export default APITheNewsAPIComV1NewsTopWrapperRepository;