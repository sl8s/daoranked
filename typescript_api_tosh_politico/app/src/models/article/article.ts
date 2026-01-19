import { BaseModel } from "smvp_typescript";

class Article extends BaseModel {
    public readonly newsDayId: string;
    public readonly languageId: string;
    public readonly countryId: string;
    public readonly publishedAt: Date;
    public readonly title: string;
    public readonly description: string;
    public readonly keywords: string;
    public readonly snippet: string;
    public readonly url: string;
    public readonly imageUrl: string;
    public readonly source: string;

    public constructor(
        id: string,
        newsDayId: string,
        languageId: string,
        countryId: string,
        publishedAt: Date,
        title: string,
        description: string,
        keywords: string,
        snippet: string,
        url: string,
        imageUrl: string,
        source: string)
    {
        super(id);
        this.newsDayId = newsDayId;
        this.languageId = languageId;
        this.countryId = countryId;
        this.publishedAt = publishedAt;
        this.title = title;
        this.description = description;
        this.keywords = keywords;
        this.snippet = snippet;
        this.url = url;
        this.imageUrl = imageUrl;
        this.source = source;
    }

    public override clone(): Article {
        return new Article(
            this.id,
            this.newsDayId,
            this.languageId,
            this.countryId, 
            this.publishedAt, 
            this.title, 
            this.description,
            this.keywords,
            this.snippet,
            this.url,
            this.imageUrl,
            this.source);
    }

    public override toMap(): Record<string, any> {
        return {
            "id": this.id,
            "news_day_id" : this.newsDayId,
            "language_id" : this.languageId,
            "country_id" : this.countryId,
            "published_at" : this.publishedAt,
            "title" : this.title,
            "description" : this.description,
            "keywords" : this.keywords,
            "snippet" : this.snippet,
            "url" : this.url,
            "image_url" : this.imageUrl,
            "source" : this.source
        };
    }
    
    public override toString(): string {
        return "Article(id: " + this.id + ", " + 
            "newsDayId: " + this.newsDayId + ", " + 
            "languageId: " + this.languageId + ", " + 
            "countryId: " + this.countryId + ", " + 
            "publishedAt: " + this.publishedAt + ", " + 
            "title: " + this.title + ", " + 
            "description: " + this.description + ", " + 
            "keywords: " + this.keywords + ", " + 
            "snippet: " + this.snippet + ", " + 
            "url: " + this.url + ", " + 
            "imageUrl: " + this.imageUrl + ", " + 
            "source: " + this.source + ")";
    }
}

export default Article;