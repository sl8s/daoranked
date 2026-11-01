package models

import (
	"fmt"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Quantity interface {
	smvgo.IModel
	Number() int
	final()
}

type quantity struct {
	number int
}

func (q quantity) Id() string {
	return fmt.Sprintf("%d", q.number)
}

func (q quantity) Number() int {
	return q.number
}

func (q quantity) Clone() smvgo.IModel {
	return quantity{
		number: q.number,
	}
}

func (q quantity) ToMap() map[string]any {
	return map[string]any{"number": q.number}
}

func (q quantity) final() {
}

func NewQuantity(number int) Quantity {
	return quantity{
		number: number,
	}
}
