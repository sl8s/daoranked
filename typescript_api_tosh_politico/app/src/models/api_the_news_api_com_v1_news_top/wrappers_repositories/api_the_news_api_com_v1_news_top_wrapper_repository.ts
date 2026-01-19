import { BaseModelWrapperRepository } from "smvp_typescript";
import APITheNewsAPIComV1NewsTopWrapper from "../wrappers/api_the_news_api_com_v1_news_top_wrapper";
import ArrayAPITheNewsAPIComV1NewsTopWrapper from "../wrappers/array_api_the_news_api_com_v1_news_top_wrapper";

class APITheNewsAPIComV1NewsTopWrapperRepository<T extends APITheNewsAPIComV1NewsTopWrapper, Y extends ArrayAPITheNewsAPIComV1NewsTopWrapper> extends BaseModelWrapperRepository {
    public constructor() {
        super();
    }

    public override dispose(): void {
    }
}

export default APITheNewsAPIComV1NewsTopWrapperRepository;