import { BaseModelIterator } from "smvp_typescript";
import Localization from "../localization";

class LocalizationFromKeyByKeyIterator<T extends Localization> extends BaseModelIterator<T> {
    public readonly key: string;

    public constructor(key: string) {
        super(0);
        this.key = key;
    }

    public override next(): T {
        let currentModel: T = this.arrayModel[0];
        this.arrayModel.splice(0,1);
        return currentModel;
    }

    public override hasNext(): boolean {
        if(this.arrayModel.length <= 0) {
            return false;
        }
        if(this.arrayModel[0].key === this.key) {
            return true;
        }
        this.arrayModel.splice(0,1);
        for(let i = 0; i < this.arrayModel.length; i++) {
            if(this.arrayModel[i].key !== this.key) {
                this.arrayModel.splice(i,1);
                continue;
            }
        }
        return this.arrayModel.length > 0;
    }
}

export default LocalizationFromKeyByKeyIterator;