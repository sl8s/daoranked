import cors from "cors";
import express, { Application } from "express";
import { Server } from "http";
import checkDBSRouter from "./routers/check_dbs_router";
import homeRouter from "./routers/home_router";
import v1DateRouter from "./routers/v1_date_router";
import v1HistoryRouter from "./routers/v1_history_router";
import v1LatestRouter from "./routers/v1_latest_router";
import { launch, shutdown } from "./utilities/server_methods";

const application: Application = express();
const port: number = Number(process.env.PORT) || 3000;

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