import express, { Request, Response } from "express";
import DefaultPostgreSQLService from "../services/postgre_sql_service/default_postgre_sql_service";

const router = express.Router();

async function readyRouter(_req: Request, res: Response): Promise<void> {
    const defaultPostgreSQLService = DefaultPostgreSQLService.instance;
    const isDBAlive = await defaultPostgreSQLService.isDBAlive();
    res.status(200).json({
        "timestamp" : new Date().toLocaleString(),
        "services" : [
            { 
                "name" : "default_postgre_sql_service",
                "is_dead" : isDBAlive.exceptionAdapter.hasException()
            }
        ]
    });
}

router.get("/ready", readyRouter);

export default router;