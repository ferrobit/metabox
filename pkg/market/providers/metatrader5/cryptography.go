package metatrader5

type EnumCryptMethod Int

type Cryptography interface {
	CryptEncode(method EnumCryptMethod, data, key []Uchar, result *[]Uchar) Int
	CryptDecode(method EnumCryptMethod, data, key []Uchar, result *[]Uchar) Int
}

type CryptographyStub struct{}

const (
	CryptBase64 EnumCryptMethod = iota
	CryptDes
	CryptAes128
	CryptAes256
	CryptHashMd5
	CryptHashSha1
	CryptHashSha256
	CryptArchZip
)

var _ Cryptography = CryptographyStub{}

func (self CryptographyStub) CryptEncode(method EnumCryptMethod, data, key []Uchar,
	result *[]Uchar) Int {
	panic("metatrader5.Cryptography.CryptEncode is not implemented")
}

func (self CryptographyStub) CryptDecode(method EnumCryptMethod, data, key []Uchar,
	result *[]Uchar) Int {
	panic("metatrader5.Cryptography.CryptDecode is not implemented")
}
