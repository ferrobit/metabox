package types

type EnumCryptMethod Int

type Cryptography interface {
	CryptEncode(method EnumCryptMethod, data, key []Uchar, result *[]Uchar) Int
	CryptDecode(method EnumCryptMethod, data, key []Uchar, result *[]Uchar) Int
}

type CryptographyStub struct{}

var _ Cryptography = CryptographyStub{}

func (self CryptographyStub) CryptEncode(method EnumCryptMethod, data, key []Uchar,
	result *[]Uchar) Int {
	panic("types.Cryptography.CryptEncode is not implemented")
}

func (self CryptographyStub) CryptDecode(method EnumCryptMethod, data, key []Uchar,
	result *[]Uchar) Int {
	panic("types.Cryptography.CryptDecode is not implemented")
}
