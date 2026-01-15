import express, { Request, Response } from "express";
import DefaultPostgreSQLService from "../services/postgre_sql_service/default_postgre_sql_service";
import BasePostgreSQLService from "../services/postgre_sql_service/base_postgre_sql_service";
import { BaseModel } from "smvp_typescript";

const router = express.Router();

async function qw(arrayPostgreSQLService: Array<BasePostgreSQLService>) {
    const array = Array<BaseModel>();
   // const map: Record<string,any> = array.map((value) => value.toMap());
    for(const itemPostgreSQLService of arrayPostgreSQLService) {
        const isDBAlive = await itemPostgreSQLService.isDBAlive();
        // itemPostgreSQLService.constructor.name;
        // array.push();

    }
}

async function checkDBSRouter(_req: Request, res: Response): Promise<void> {
    const arrayPostgreSQLService = new Array<BasePostgreSQLService>();
    arrayPostgreSQLService.push(DefaultPostgreSQLService.instance);
    const defaultPostgreSQLService = DefaultPostgreSQLService.instance;
    const isDBAlive = await defaultPostgreSQLService.isDBAlive();
    res.status(200).json({
        "timestamp" : new Date().toLocaleString(),
        "dbs" : [
            { 
                "name" : "default_postgre_sql_service",
                "is_dead" : isDBAlive.exceptionAdapter.hasException()
            }
        ]
    });
}

router.get("/checkdbs", checkDBSRouter);

export default router;