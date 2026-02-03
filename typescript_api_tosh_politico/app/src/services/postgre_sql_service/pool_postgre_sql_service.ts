import { ClientBase, Pool } from "pg";
import { EnumGuilty, LocalException, Result } from "smvp_typescript";
import BasePostgreSQLService from "./base_postgre_sql_service.js";

class PoolPostgreSQLService extends BasePostgreSQLService {
    public static readonly instance = new PoolPostgreSQLService();
    private pool: Pool | null;

    private constructor() {
        super();
        this.pool = null;
    }

    public override async isDBAlive(): Promise<Result> {
        try {
            await this.request(async (clientBase) => {
                return await clientBase.query("SELECT 1");
            });
            return Result.success();
        } catch(exception: any) {
            return Result.exception(new LocalException(
                "PoolPostgreSQLService",
                "DB is dead",
                EnumGuilty.developer,
                exception.toString()));
        }
    }

    public override async connect(map: Record<string,any>): Promise<void> {
        if(this.pool !== null) {
            return;
        }
        const databaseUrl = process.env.POSTGRES_DATABASE_URL;
        if(databaseUrl) {
            this.pool = new Pool({
                connectionString: databaseUrl,
                client_encoding: "UTF8",
                max: map["max"] ?? 2
            });
            const client = await this.pool.connect();
            client.release();
            return;
        }
        this.pool = new Pool({
            host: process.env.DB_DEPENDENCY_NAME,
            user: process.env.POSTGRES_USER,
            password: process.env.POSTGRES_PASSWORD,
            database: process.env.POSTGRES_DB,
            port: Number(process.env.POSTGRES_PORT) || 0,
            client_encoding: "UTF8",
            max: map["max"] ?? 2
        });
        const client = await this.pool.connect();
        client.release();
    }

    public override async disconnect(): Promise<void> {
        if(this.pool === null) {
            return;
        }
        await this.pool.end();
        this.pool = null;
    }

    public override async request<T>(callback: (clientBase: ClientBase) => Promise<T>): Promise<T> {
        if(this.pool === null) {
            throw new LocalException(
                "PoolPostgreSQLService",
                "DB is dead",
                EnumGuilty.developer,
                "this.pool = null. Fix please !!!");
        }
        const client = await this.pool.connect();
        try {
            return await callback(client);
        } finally {
            client.release();
        }
    }
}

export default PoolPostgreSQLService;