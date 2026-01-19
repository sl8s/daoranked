import { BaseModelWrapperRepository } from "smvp_typescript";
import BasePostgreSQLService from "../../../services/postgre_sql_service/base_postgre_sql_service";
import ArrayArticleWrapper from "../wrappers/array_article_wrapper";
import ArticleWrapper from "../wrappers/article_wrapper";

class ArticleWrapperRepository<T extends ArticleWrapper, Y extends ArrayArticleWrapper> extends BaseModelWrapperRepository {
    protected readonly basePostgreSQLService: BasePostgreSQLService;

    public constructor(basePostgreSQLService: BasePostgreSQLService) {
        super();
        this.basePostgreSQLService = basePostgreSQLService;
    }

    public override dispose(): void {
    }
}

export default ArticleWrapperRepository;