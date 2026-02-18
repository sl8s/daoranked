import { BaseModelWrapperRepository, EnumGuilty, LocalException, NetworkException, ResultModelWrapper } from "smvp_typescript";
import APIFreeDeeplComV2TranslateWrapper from "../wrappers/api_free_deepl_com_v2_translate_wrapper.js";
import ArrayAPIFreeDeeplComV2TranslateWrapper from "../wrappers/array_api_free_deepl_com_v2_translate_wrapper.js";

class APIFreeDeeplComV2TranslateWrapperRepository<T extends APIFreeDeeplComV2TranslateWrapper, Y extends ArrayAPIFreeDeeplComV2TranslateWrapper> extends BaseModelWrapperRepository {
    public constructor() {
        super();
    }

    public override dispose(): void {
    }

    public async getAPIFreeDeeplComV2TranslateByLanguageCodeAndArrayStr(languageCode: string, arrayStr: Array<string>): Promise<ResultModelWrapper<T>> {
        try {
            const response = await fetch("https://api-free.deepl.com/v2/translate",{
                method: "POST",
                headers: { 
                    "Content-Type" : "application/json",
                    "Authorization" : process.env.TOKEN_FROM_API_FREE_DEEPL_COM ?? ""
                },
                body: JSON.stringify({
                    "text" : arrayStr,
                    "target_lang" : languageCode
                })
            });
            if(response.status !== 200) {
                throw NetworkException.fromSourceAndKeyAndStatusCode(
                    "APIFreeDeeplComV2TranslateWrapperRepository",
                    response.status.toString(),
                    response.status);
            }
            const responseJson = await response.json();
            const responseMap = new Map(Object.entries(responseJson));
            const translations = this.getSafeValue<Array<Map<string,any>>>(responseMap, "translations", []);
            const newTranslations: Array<Record<string,any>> = [];
            for(const itemTranslation of translations) {
                newTranslations.push({
                    "text" : this.getSafeValue<string>(itemTranslation, "text", ""),
                    "detected_source_language" : this.getSafeValue<string>(itemTranslation, "detected_source_language", "")
                });
            }
            return ResultModelWrapper.success(new APIFreeDeeplComV2TranslateWrapper({"translations" : newTranslations}) as T);
        } catch(exception: any) {
            if(exception instanceof NetworkException) {
                return ResultModelWrapper.exception(exception);
            }
            return ResultModelWrapper.exception(new LocalException(
                "APIFreeDeeplComV2TranslateWrapperRepository",
                "unknown",
                EnumGuilty.device,
                exception.toString()));
        }
    }
}

export default APIFreeDeeplComV2TranslateWrapperRepository;