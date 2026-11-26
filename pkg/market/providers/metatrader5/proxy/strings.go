package proxy

type Strings struct {
	values map[string]string
	limit  int
}

const InternLength = 64

func NewStrings(limit int) *Strings {
	return &Strings{values: make(map[string]string, limit), limit: limit}
}

func (self *Strings) Get(data []byte) string {
	if len(data) == 0 {
		return ""
	} else if value, ok := self.values[string(data)]; ok {
		return value
	}
	value := string(data)
	if len(value) <= InternLength && len(self.values) < self.limit {
		self.values[value] = value
	}
	return value
}
