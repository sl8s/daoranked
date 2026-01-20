import express, { Request, Response } from "express";

const router = express.Router();

function v1HistoryRouter(_req: Request, res: Response): void {
    res.status(200).json({
        "01-16-2012" : [
            {
                "United State America" : [
                    {
                        "title" : ""
                    },
                    {
                        "title" : ""
                    }
                ],
            },
            {
                "Ukraine" : [
                    {
                        "title" : ""
                    },
                    {
                        "title" : ""
                    }
                ],
            }
        ],
        "01-15-2012" : [
            {
                "Russia" : [
                    {
                       "title" : ""
                    },
                    {
                       "title" : "" 
                    }
                ],
            },
            {
                "France" : [
                    {
                        "title" : ""
                    },
                    {
                        "title" : ""
                    }
                ],
            }
        ],
    });
}

router.get("/v1/history", v1HistoryRouter);

export default router;