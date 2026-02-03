import { BaseModelWrapper } from "smvp_typescript";
import APITheNewsAPIComV1NewsTopParameterData from "../../api_the_news_api_com_v1_news_top_parameter_data/api_the_news_api_com_v1_news_top_parameter_data.js";
import ArrayAPITheNewsAPIComV1NewsTopParameterData from "../../api_the_news_api_com_v1_news_top_parameter_data/array_api_the_news_api_com_v1_news_top_parameter_data.js";
import APITheNewsAPIComV1NewsTopParameterMeta from "../../api_the_news_api_com_v1_news_top_parameter_meta/api_the_news_api_com_v1_news_top_parameter_meta.js";
import APITheNewsAPIComV1NewsTop from "../api_the_news_api_com_v1_news_top.js";

class APITheNewsAPIComV1NewsTopWrapper extends BaseModelWrapper {
    public constructor(map: Record<string,any>) {
        super(map);
    }

    public override fromMap(): APITheNewsAPIComV1NewsTop {
        const arrayAPITheNewsAPIComV1NewsTopParameterData = new Array<APITheNewsAPIComV1NewsTopParameterData>();
        for(const itemData of this.map["data"]) {
            arrayAPITheNewsAPIComV1NewsTopParameterData.push(
                new APITheNewsAPIComV1NewsTopParameterData(
                    itemData["uuid"],
                    itemData["title"],
                    itemData["description"],
                    itemData["keywords"],
                    itemData["snippet"],
                    itemData["url"],
                    itemData["image_url"],
                    itemData["language"],
                    itemData["published_at"],
                    itemData["source"],
                    itemData["categories"],
                    itemData["locale"]));
        }
        return new APITheNewsAPIComV1NewsTop(
            new APITheNewsAPIComV1NewsTopParameterMeta(
                this.map["meta"]["found"],
                this.map["meta"]["returned"],
                this.map["meta"]["limit"],
                this.map["meta"]["page"]),
            new ArrayAPITheNewsAPIComV1NewsTopParameterData(arrayAPITheNewsAPIComV1NewsTopParameterData));
    }
}

export default APITheNewsAPIComV1NewsTopWrapper;