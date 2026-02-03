import { BaseModelWrapperRepository } from "smvp_typescript";
import APITheNewsAPIComV1NewsTopParameterDataWrapper from "../wrappers/api_the_news_api_com_v1_news_top_parameter_data_wrapper.js";
import ArrayAPITheNewsAPIComV1NewsTopParameterDataWrapper from "../wrappers/array_api_the_news_api_com_v1_news_top_parameter_data_wrapper.js";

class APITheNewsAPIComV1NewsTopParameterDataWrapperRepository<T extends APITheNewsAPIComV1NewsTopParameterDataWrapper, Y extends ArrayAPITheNewsAPIComV1NewsTopParameterDataWrapper> extends BaseModelWrapperRepository {
    public constructor() {
        super();
    }

    public override dispose(): void {
    }
}

export default APITheNewsAPIComV1NewsTopParameterDataWrapperRepository;