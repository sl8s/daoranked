import express, { Request, Response } from "express";

const router = express.Router();

function exampleRouter(_req: Request, res: Response): void {
    res.status(200).json({
        "timestamp" : new Date().toLocaleString(),
        "message" : "Success"
    });
}

router.get("/example", exampleRouter);

export default router;