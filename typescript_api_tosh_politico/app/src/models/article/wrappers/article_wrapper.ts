import { BaseModelWrapper } from "smvp_typescript";
import Article from "../article.js";

class ArticleWrapper extends BaseModelWrapper {
    public constructor(map: Record<string,any>) {
        super(map);
    }

    public override fromMap(): Article {
        return new Article(
            this.map["id"], 
            this.map["news_day_id"],
            this.map["language_id"], 
            this.map["country_id"], 
            this.map["published_at"],
            this.map["title"],
            this.map["description"],
            this.map["keywords"],
            this.map["snippet"],
            this.map["url"],
            this.map["image_url"],
            this.map["source"]);
    }
}

export default ArticleWrapper;