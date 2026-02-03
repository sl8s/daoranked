import { ClientBase, Client } from "pg";
import { EnumGuilty, LocalException, Result } from "smvp_typescript";
import BasePostgreSQLService from "./base_postgre_sql_service.js";

class DefaultPostgreSQLService extends BasePostgreSQLService {
    public static readonly instance = new DefaultPostgreSQLService();
    private client: Client | null;

    private constructor() {
        super();
        this.client = null;
    }

    public override async isDBAlive(): Promise<Result> {
        try {
            await this.request(async (clientBase) => {
                return await clientBase.query("SELECT 1");
            });
            return Result.success();
        } catch(exception: any) {
            return Result.exception(new LocalException(
                "DefaultPostgreSQLService",
                "DB is dead",
                EnumGuilty.developer,
                exception.toString()));
        }
    }

    public override async connect(_map: Record<string,any>): Promise<void> {
        if(this.client !== null) {
            return;
        }
        const databaseUrl = process.env.POSTGRES_DATABASE_URL;
        if(databaseUrl) {
            this.client = new Client({
                connectionString: databaseUrl,
                client_encoding: "UTF8"
            });
            await this.client.connect();
            return;
        }
        this.client = new Client({
            host: process.env.DB_DEPENDENCY_NAME,
            user: process.env.POSTGRES_USER,
            password: process.env.POSTGRES_PASSWORD,
            database: process.env.POSTGRES_DB,
            port: Number(process.env.POSTGRES_PORT) || 0,
            client_encoding: "UTF8"
        });
        await this.client.connect();
    }

    public override async disconnect(): Promise<void> {
        if(this.client === null) {
            return;
        }
        await this.client.end();
        this.client = null;
    }

    public override async request<T>(callback: (clientBase: ClientBase) => Promise<T>): Promise<T> {
        if(this.client === null) {
            throw new LocalException(
                "DefaultPostgreSQLService",
                "DB is dead",
                EnumGuilty.developer,
                "this.client = null. Fix please !!!");
        }
        return await callback(this.client);
    }
}

export default DefaultPostgreSQLService;