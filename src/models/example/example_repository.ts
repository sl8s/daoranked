import { BaseModelRepository, ResultModel } from "smv_typescript";
import Example from "./example.js";
import ArrayExample from "./array_example.js";

class ExampleRepository<T extends Example, Y extends ArrayExample<T>> extends BaseModelRepository {
    public constructor() {
        super();
    }

    public override dispose(): void {
    }
    
    public async getExampleFromPostgreSQLService(): Promise<ResultModel<T>> {
        throw Error();
    }
}

export default ExampleRepository;