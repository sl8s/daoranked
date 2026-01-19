import Article from "../article";
import ArrayArticle from "../array_article";
import ArticleWrapper from "./article_wrapper";
import { BaseArrayModelWrapper } from "smvp_typescript";

class ArrayArticleWrapper extends BaseArrayModelWrapper {
    public constructor(arrayMap: Array<Record<string,any>>) {
        super(arrayMap);
    }
    
    public override fromArrayMap(): ArrayArticle<Article> {
        const arrayModel = new Array<Article>();
        for(const itemMap of this.arrayMap) {
            const modelWrapper = new ArticleWrapper(itemMap);
            arrayModel.push(modelWrapper.fromMap());
        }
        return new ArrayArticle(arrayModel);
    }
}

export default ArrayArticleWrapper;