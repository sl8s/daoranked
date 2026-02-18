import path from "path";
import fs from "fs";
import { debugPrint } from "smvp_typescript";

async function writeAndReadFileJSONTest(): Promise<void> {
    const data = { "name": "John", "age": 30 };
    const filePath = path.join(process.cwd(), "tmp/test.json");
    await fs.promises.mkdir(path.join(process.cwd(), "tmp/"), { recursive: true });
    await fs.promises.writeFile(filePath, JSON.stringify(data, null, 2), "utf8");
    const fileContent = await fs.promises.readFile(filePath, "utf8");
    const dataParse = JSON.parse(fileContent);
    debugPrint(dataParse["name"]);
}

writeAndReadFileJSONTest();