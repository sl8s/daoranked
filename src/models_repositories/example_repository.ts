import { BaseModelRepository, ResultModel } from "smv_typescript";
import Example from "../models/example/example.js";
import ArrayExample from "../models/example/array_example.js";

class ExampleRepository<T extends Example, Y extends ArrayExample<T>> extends BaseModelRepository<T,Y> {
    public constructor() {
        super();
    }

    public override dispose(): void {
    }
	
	public async getExampleFromPostgreSQLService(): Promise<ResultModel<T>> {
        throw Error();
    }
	
	protected override fromMap(map: Map<string,any> | Record<string,any>): T {
		return new Example(this.getSafeValue<string>(map,"id","")) as T;
	}
	
	protected override fromArrayMap(arrayMap: Array<Map<string,any>> | Array<Record<string,any>>): Y {
		const newArrayModel = new Array<T>();
        for(const itemMap of arrayMap) {
            newArrayModel.push(new Example(this.getSafeValue<string>(itemMap,"id","")) as T);
        }
		return new ArrayExample<T>(newArrayModel) as Y;
	}
}

export default ExampleRepository;