package virtual

import "orion.io/tools/metabox/pkg/market/providers/mt5/types"

const UserErrorFirst = 65536

func (self *Virtual) GetLastError() Int {
	return self.lastError
}

func (self *Virtual) ResetLastError() {
	self.lastError = Int(types.ErrSuccess)
}

func (self *Virtual) SetUserError(userError Ushort) {
	self.lastError = UserErrorFirst + Int(userError)
}
