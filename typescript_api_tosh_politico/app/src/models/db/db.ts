import { BaseModel } from "smvp_typescript";

class DB extends BaseModel {
    public readonly name: string;
    public readonly isAlive: boolean;

    public constructor(name: string, isAlive: boolean) {
        super("");
        this.name = name;
        this.isAlive = isAlive;
    }

    public override clone(): DB {
        return new DB(this.name, this.isAlive);
    }

    public override toMap(): Record<string, any> {
        return {
            "name": this.name,
            "is_alive" : this.isAlive
        };
    }
    
    public override toString(): string {
        return "DB(name: " + this.name + ", " + 
            "isAlive: " + this.isAlive + ")";
    }
}

export default DB;