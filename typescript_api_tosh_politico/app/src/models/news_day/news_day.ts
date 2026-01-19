import { BaseModel } from "smvp_typescript";

class NewsDay extends BaseModel {
    public readonly publishedAt: Date;

    public constructor(id: string, publishedAt: Date) {
        super(id);
        this.publishedAt = publishedAt;
    }

    public override clone(): NewsDay {
        return new NewsDay(this.id, this.publishedAt);
    }

    public override toMap(): Record<string, any> {
        return {
            "id": this.id,
            "published_at" : this.publishedAt
        };
    }
    
    public override toString(): string {
        return "NewsDay(id: " + this.id + ", " + 
            "publishedAt: " + this.publishedAt + ")";
    }
}

export default NewsDay;