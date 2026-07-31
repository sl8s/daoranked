import path from "path";
import fs from "fs";
import { debugPrint } from "smv_typescript";

async function writeAndReadFileJSONCustomTest(str: string): Promise<void> {
    const data = { "name": str };
    const filePath = path.join(process.cwd(), "tmp/test.json");
    await fs.promises.mkdir(path.join(process.cwd(), "tmp/"), { recursive: true });
    await fs.promises.writeFile(filePath, JSON.stringify(data, null, 2), "utf8");
    const fileContent = await fs.promises.readFile(filePath, "utf8");
    const dataParse = JSON.parse(fileContent);
    debugPrint(dataParse["name"]);
}

writeAndReadFileJSONCustomTest(process.argv[2] ?? "Default");