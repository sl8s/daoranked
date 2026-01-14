import express, { Request, Response } from "express";

const router = express.Router();

function homeRouter(_req: Request, res: Response): void {
    res.status(200).json({
        "timestamp" : new Date().toLocaleString(),
        "languages" : ["en","de","fr","ru","uk"],
        "urls" : []
    });
}

router.get("/", homeRouter);

export default router;