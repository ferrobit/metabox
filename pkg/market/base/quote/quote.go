package quote

import "orion.io/tools/metabox/pkg/utils"

type Quote struct {
	Time  Time
	Price Price
}

func (self *Quote) Key() []byte {
	return utils.MakeSlice(&self.Time)
}

func (self *Quote) Value() []byte {
	return utils.MakeSlice(&self.Price)
}
