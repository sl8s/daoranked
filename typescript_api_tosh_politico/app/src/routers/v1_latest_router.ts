import express, { Request, Response } from "express";

const router = express.Router();

function v1LatestRouter(_req: Request, res: Response): void {
    res.status(200).json({
        "Published At" : "01-15-2012",
        "United State America" : [
            {
                "title" : ""
            },
            {
                "title" : ""
            }
        ],
        "Russia" : [
            {
                "title" : ""
            },
            {
                "title" : ""
            }
        ],
    });
}

router.get("/v1/latest", v1LatestRouter);

export default router;