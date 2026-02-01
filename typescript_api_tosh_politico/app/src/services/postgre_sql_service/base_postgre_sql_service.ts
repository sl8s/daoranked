import { ClientBase } from "pg";
import { Result } from "smvp_typescript";

abstract class BasePostgreSQLService {
    protected constructor() {
    }

    public abstract isDBAlive(): Promise<Result>;
    public abstract connect(map: Record<string,any>): Promise<void>;
    public abstract disconnect(): Promise<void>;
    public abstract request<T>(callback: (clientBase: ClientBase) => Promise<T>): Promise<T>;
}

export default BasePostgreSQLService;