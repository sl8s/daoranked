import { BaseModelWrapper } from "smvp_typescript";
import APITheNewsAPIComV1NewsTopParameterData from "../api_the_news_api_com_v1_news_top_parameter_data.js";

class APITheNewsAPIComV1NewsTopParameterDataWrapper extends BaseModelWrapper {
    public constructor(map: Record<string,any>) {
        super(map);
    }

    public override fromMap(): APITheNewsAPIComV1NewsTopParameterData {
        return new APITheNewsAPIComV1NewsTopParameterData(
            this.map["uuid"],
            this.map["title"],
            this.map["description"],
            this.map["keywords"],
            this.map["snippet"],
            this.map["url"],
            this.map["image_url"],
            this.map["language"],
            this.map["published_at"],
            this.map["source"],
            this.map["categories"],
            this.map["locale"]);
    }
}

export default APITheNewsAPIComV1NewsTopParameterDataWrapper;