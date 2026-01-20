import cors from "cors";
import express, { Application } from "express";
import dotenv from "dotenv";
import path from "path";
import { Server } from "http";
import { shutdown, launch } from "./utilities/server_methods";
import homeRouter from "./routers/home_router";
import checkDBSRouter from "./routers/check_dbs_router";
import v1LatestRouter from "./routers/v1_latest_router";
import v1DateRouter from "./routers/v1_date_router";
import v1HistoryRouter from "./routers/v1_history_router";

dotenv.config({ path: path.resolve(process.cwd(), "..", ".env") });

const application: Application = express();
const port: number = Number(process.env.APP_PORT) || 0;

application.use(cors({
    methods: ["GET"],
    exposedHeaders: ["Content-Length", "ETag"],
    maxAge: 86400,
}));
application.use(express.json());
application.use(express.urlencoded({ extended: true }));
application.use("/", homeRouter);
application.use("/", checkDBSRouter);
application.use("/v1/", v1LatestRouter);
application.use("/v1/", v1DateRouter);
application.use("/v1/", v1HistoryRouter);
const server: Server = application.listen(port, () => launch(port));
process.on("SIGINT", () => shutdown(server,"SIGINT"));
process.on("SIGTERM", () => shutdown(server,"SIGTERM"));