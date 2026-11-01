package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Jsonip interface {
	smvgo.IModel
	Ip() string
	final()
}

type jsonip struct {
	ip string
}

func (j jsonip) Id() string {
	return j.ip
}

func (j jsonip) Ip() string {
	return j.ip
}

func (j jsonip) Clone() smvgo.IModel {
	return jsonip{
		ip: j.ip,
	}
}

func (j jsonip) ToMap() map[string]any {
	return map[string]any{"ip": j.ip}
}

func (j jsonip) final() {
}

func NewJsonip(ip string) Jsonip {
	return jsonip{
		ip: ip,
	}
}
