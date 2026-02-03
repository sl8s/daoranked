import { BaseModelWrapperRepository } from "smvp_typescript";
import APITheNewsAPIComV1NewsTopParameterMetaWrapper from "../wrappers/api_the_news_api_com_v1_news_top_parameter_meta_wrapper.js";
import ArrayAPITheNewsAPIComV1NewsTopParameterMetaWrapper from "../wrappers/array_api_the_news_api_com_v1_news_top_parameter_meta_wrapper.js";

class APITheNewsAPIComV1NewsTopParameterMetaWrapperRepository<T extends APITheNewsAPIComV1NewsTopParameterMetaWrapper, Y extends ArrayAPITheNewsAPIComV1NewsTopParameterMetaWrapper> extends BaseModelWrapperRepository {
    public constructor() {
        super();
    }

    public override dispose(): void {
    }
}

export default APITheNewsAPIComV1NewsTopParameterMetaWrapperRepository;