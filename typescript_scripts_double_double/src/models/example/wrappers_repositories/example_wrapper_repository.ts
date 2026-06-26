import { BaseModelWrapperRepository, ResultModelWrapper } from "smvp_typescript";
import ExampleWrapper from "../wrappers/example_wrapper.js";
import ArrayExampleWrapper from "../wrappers/array_example_wrapper.js";

class ExampleWrapperRepository<T extends ExampleWrapper, Y extends ArrayExampleWrapper> extends BaseModelWrapperRepository {
    public constructor() {
        super();
    }

    public override dispose(): void {
    }
    
    public async getExampleFromPostgreSQLService(): Promise<ResultModelWrapper<T>> {
        throw Error();
    }
}

export default ExampleWrapperRepository;