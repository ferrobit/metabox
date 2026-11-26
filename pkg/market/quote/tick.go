package quote

import "orion.io/tools/metabox/pkg/utils"

type Tick struct {
	Time  Time
	Price Price
}

func (self *Tick) Key() []byte {
	return utils.MakeSlice(&self.Time)
}

func (self *Tick) Value() []byte {
	return utils.MakeSlice(&self.Price)
}
