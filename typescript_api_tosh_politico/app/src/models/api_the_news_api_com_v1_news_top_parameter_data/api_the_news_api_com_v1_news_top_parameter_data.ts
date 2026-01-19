import { BaseModel } from "smvp_typescript";

class APITheNewsAPIComV1NewsTopParameterData extends BaseModel {
    public readonly uuid: string;
    public readonly title: string;
    public readonly description: string;
    public readonly keywords: string;
    public readonly snippet: string;
    public readonly url: string;
    public readonly imageUrl: string;
    public readonly language: string;
    public readonly publishedAt: string;
    public readonly source: string;
    public readonly categories: Array<string>;
    public readonly locale: string;

    public constructor(
        uuid: string,
        title: string,
        description: string,
        keywords: string,
        snippet: string,
        url: string,
        imageUrl: string,
        language: string,
        publishedAt: string,
        source: string,
        categories: Array<string>,
        locale: string)
    {
        super(uuid);
        this.uuid = uuid;
        this.title = title;
        this.description = description;
        this.keywords = keywords;
        this.snippet = snippet;
        this.url = url;
        this.imageUrl = imageUrl;
        this.language = language;
        this.publishedAt = publishedAt;
        this.source = source;
        this.categories = categories;
        this.locale = locale;
    }

    public override clone(): APITheNewsAPIComV1NewsTopParameterData {
        return new APITheNewsAPIComV1NewsTopParameterData(
            this.uuid,
            this.title,
            this.description,
            this.keywords,
            this.snippet,
            this.url,
            this.imageUrl,
            this.language,
            this.publishedAt,
            this.source,
            this.categories,
            this.locale);
    }

    public override toMap(): Record<string, any> {
        return {
            "uuid" : this.uuid,
            "title" : this.title,
            "description" : this.description,
            "keywords" : this.keywords,
            "snippet" : this.snippet,
            "url" : this.url,
            "image_url" : this.imageUrl,
            "language" : this.language,
            "published_at" : this.publishedAt,
            "source" : this.source,
            "categories" : this.categories,
            "locale" : this.locale
        };
    }
    
    public override toString(): string {
        return "APITheNewsAPIComV1NewsTopParameterData(uuid: " + this.uuid + ", " +
            "title: " + this.title + ", " +
            "description: " + this.description + ", " +
            "keywords: " + this.keywords + ", " +
            "snippet: " + this.snippet + ", " +
            "url: " + this.url + ", " +
            "imageUrl: " + this.imageUrl + ", " +
            "language: " + this.language + ", " +
            "publishedAt: " + this.publishedAt + ", " +
            "source: " + this.source + ", " +
            "categories: " + this.categories + ", " +
            "locale: " + this.locale + ")";
    }
}

export default APITheNewsAPIComV1NewsTopParameterData;