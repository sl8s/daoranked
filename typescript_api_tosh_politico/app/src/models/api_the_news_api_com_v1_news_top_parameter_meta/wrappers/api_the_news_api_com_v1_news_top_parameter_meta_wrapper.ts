import { BaseModelWrapper } from "smvp_typescript";
import APITheNewsAPIComV1NewsTopParameterMeta from "../api_the_news_api_com_v1_news_top_parameter_meta.js";

class APITheNewsAPIComV1NewsTopParameterMetaWrapper extends BaseModelWrapper {
    public constructor(map: Record<string,any>) {
        super(map);
    }

    public override fromMap(): APITheNewsAPIComV1NewsTopParameterMeta {
        return new APITheNewsAPIComV1NewsTopParameterMeta(
            this.map["found"],
            this.map["returned"],
            this.map["limit"],
            this.map["page"]);
    }
}

export default APITheNewsAPIComV1NewsTopParameterMetaWrapper;