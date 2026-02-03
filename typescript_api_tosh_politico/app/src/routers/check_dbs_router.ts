import express, { Request, Response } from "express";
import { debugPrintMethod, ExceptionAdapter } from "smvp_typescript";
import DBWrapperRepository from "../models/db/wrappers_repositories/db_wrapper_repository.js";
import DefaultPostgreSQLService from "../services/postgre_sql_service/default_postgre_sql_service.js";
import PoolPostgreSQLService from "../services/postgre_sql_service/pool_postgre_sql_service.js";

const router = express.Router();

async function checkDBSRouter(_req: Request, res: Response): Promise<void> {
    const dbWrapperRepository = new DBWrapperRepository([
        DefaultPostgreSQLService.instance,
        PoolPostgreSQLService.instance
    ]);
    const resultArrayDB = await dbWrapperRepository.getArrayDBFromArrayPostgreSQLServiceThatDatabasesAreAlive();
    const hasExceptionInTheResultArrayDB = resultArrayDB.exceptionAdapter.hasException();
    if(hasExceptionInTheResultArrayDB) {
        a0QQCheckDBSRouterQQHasExceptionInTheResultArrayDB(resultArrayDB.exceptionAdapter, res);
        return;
    }
    res.status(200).json({
        "timestamp" : new Date().toLocaleString(),
        "dbs" : resultArrayDB.data!.fromArrayMap().toArrayMap()
    });
}

function a0QQCheckDBSRouterQQHasExceptionInTheResultArrayDB(exceptionAdapter: ExceptionAdapter, res: Response): void {
    debugPrintMethod("a0QQCheckDBSRouterQQHasExceptionInTheResultArrayDB");
    res.status(503).json({
        "timestamp" : new Date().toLocaleString(),
        "error" : exceptionAdapter.getKey()
    });
}

router.get("/checkdbs", checkDBSRouter);

export default router;