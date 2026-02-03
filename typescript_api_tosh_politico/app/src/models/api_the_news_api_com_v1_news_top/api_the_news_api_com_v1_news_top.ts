import { BaseModel } from "smvp_typescript";
import APITheNewsAPIComV1NewsTopParameterMeta from "../api_the_news_api_com_v1_news_top_parameter_meta/api_the_news_api_com_v1_news_top_parameter_meta.js";
import ArrayAPITheNewsAPIComV1NewsTopParameterData from "../api_the_news_api_com_v1_news_top_parameter_data/array_api_the_news_api_com_v1_news_top_parameter_data.js";
import APITheNewsAPIComV1NewsTopParameterData from "../api_the_news_api_com_v1_news_top_parameter_data/api_the_news_api_com_v1_news_top_parameter_data.js";

class APITheNewsAPIComV1NewsTop extends BaseModel {
    public readonly meta: APITheNewsAPIComV1NewsTopParameterMeta;
    public readonly data: ArrayAPITheNewsAPIComV1NewsTopParameterData<APITheNewsAPIComV1NewsTopParameterData>;

    public constructor(
        meta: APITheNewsAPIComV1NewsTopParameterMeta,
        data: ArrayAPITheNewsAPIComV1NewsTopParameterData<APITheNewsAPIComV1NewsTopParameterData>)
    {
        super("");
        this.meta = meta;
        this.data = data;
    }

    public override clone(): APITheNewsAPIComV1NewsTop {
        return new APITheNewsAPIComV1NewsTop(this.meta.clone(), this.data.clone());
    }

    public override toMap(): Record<string, any> {
        return {
            "meta" : this.meta.toMap(),
            "data" : this.data.toArrayMap()
        };
    }
    
    public override toString(): string {
        return "APITheNewsAPIComV1NewsTop(meta: " + this.meta.toString() + ", " +
            "data: " + this.data.toString() + ")";
    }
}

export default APITheNewsAPIComV1NewsTop;