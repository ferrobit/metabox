package metatrader5

type EnumSocketFlags Int

type Network interface {
	SendNotification(text string) bool
	SendMail(subject, text string) bool
	SendFTP(filename, path string) bool
	WebRequest(method, url, cookie, referer string, timeout Int, data []Char, size Int, result *[]Char,
		response *string) Int
	WebRequestHeaders(method, url, headers string, timeout Int, data []Char, result *[]Char,
		response *string) Int
	SocketCreate(flags Uint) Int
	SocketConnect(socket Int, server string, port, timeout Uint) bool
	SocketClose(socket Int) bool
	SocketIsConnected(socket Int) bool
	SocketIsReadable(socket Int) Uint
	SocketIsWritable(socket Int) bool
	SocketTimeouts(socket Int, timeoutSend, timeoutReceive Uint) bool
	SocketRead(socket Int, buffer *[]Uchar, maxlen, timeout Uint) Int
	SocketSend(socket Int, buffer []Uchar, maxlen Uint) Int
	SocketTlsHandshake(socket Int, host string) bool
	SocketTlsCertificate(socket Int, subject, issuer, serial, thumbprint *string,
		expiration *Datetime) Int
	SocketTlsRead(socket Int, buffer *[]Uchar, maxlen Uint) Int
	SocketTlsReadAvailable(socket Int, buffer *[]Uchar, maxlen Uint) Int
	SocketTlsSend(socket Int, buffer []Uchar, bufferlen Uint) Int
}

type NetworkStub struct{}

const (
	SocketDefault EnumSocketFlags = iota
)

var _ Network = NetworkStub{}

func (self NetworkStub) SendNotification(text string) bool {
	panic("metatrader5.Network.SendNotification is not implemented")
}

func (self NetworkStub) SendMail(subject, text string) bool {
	panic("metatrader5.Network.SendMail is not implemented")
}

func (self NetworkStub) SendFTP(filename, path string) bool {
	panic("metatrader5.Network.SendFTP is not implemented")
}

func (self NetworkStub) WebRequest(method, url, cookie, referer string, timeout Int, data []Char,
	size Int, result *[]Char, response *string) Int {
	panic("metatrader5.Network.WebRequest is not implemented")
}

func (self NetworkStub) WebRequestHeaders(method, url, headers string, timeout Int, data []Char,
	result *[]Char, response *string) Int {
	panic("metatrader5.Network.WebRequestHeaders is not implemented")
}

func (self NetworkStub) SocketCreate(flags Uint) Int {
	panic("metatrader5.Network.SocketCreate is not implemented")
}

func (self NetworkStub) SocketConnect(socket Int, server string, port, timeout Uint) bool {
	panic("metatrader5.Network.SocketConnect is not implemented")
}

func (self NetworkStub) SocketClose(socket Int) bool {
	panic("metatrader5.Network.SocketClose is not implemented")
}

func (self NetworkStub) SocketIsConnected(socket Int) bool {
	panic("metatrader5.Network.SocketIsConnected is not implemented")
}

func (self NetworkStub) SocketIsReadable(socket Int) Uint {
	panic("metatrader5.Network.SocketIsReadable is not implemented")
}

func (self NetworkStub) SocketIsWritable(socket Int) bool {
	panic("metatrader5.Network.SocketIsWritable is not implemented")
}

func (self NetworkStub) SocketTimeouts(socket Int, timeoutSend, timeoutReceive Uint) bool {
	panic("metatrader5.Network.SocketTimeouts is not implemented")
}

func (self NetworkStub) SocketRead(socket Int, buffer *[]Uchar, maxlen, timeout Uint) Int {
	panic("metatrader5.Network.SocketRead is not implemented")
}

func (self NetworkStub) SocketSend(socket Int, buffer []Uchar, maxlen Uint) Int {
	panic("metatrader5.Network.SocketSend is not implemented")
}

func (self NetworkStub) SocketTlsHandshake(socket Int, host string) bool {
	panic("metatrader5.Network.SocketTlsHandshake is not implemented")
}

func (self NetworkStub) SocketTlsCertificate(socket Int,
	subject, issuer, serial, thumbprint *string, expiration *Datetime) Int {
	panic("metatrader5.Network.SocketTlsCertificate is not implemented")
}

func (self NetworkStub) SocketTlsRead(socket Int, buffer *[]Uchar, maxlen Uint) Int {
	panic("metatrader5.Network.SocketTlsRead is not implemented")
}

func (self NetworkStub) SocketTlsReadAvailable(socket Int, buffer *[]Uchar, maxlen Uint) Int {
	panic("metatrader5.Network.SocketTlsReadAvailable is not implemented")
}

func (self NetworkStub) SocketTlsSend(socket Int, buffer []Uchar, bufferlen Uint) Int {
	panic("metatrader5.Network.SocketTlsSend is not implemented")
}
