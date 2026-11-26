package types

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

var _ Network = NetworkStub{}

func (self NetworkStub) SendNotification(text string) bool {
	panic("types.Network.SendNotification is not implemented")
}

func (self NetworkStub) SendMail(subject, text string) bool {
	panic("types.Network.SendMail is not implemented")
}

func (self NetworkStub) SendFTP(filename, path string) bool {
	panic("types.Network.SendFTP is not implemented")
}

func (self NetworkStub) WebRequest(method, url, cookie, referer string, timeout Int, data []Char,
	size Int, result *[]Char, response *string) Int {
	panic("types.Network.WebRequest is not implemented")
}

func (self NetworkStub) WebRequestHeaders(method, url, headers string, timeout Int, data []Char,
	result *[]Char, response *string) Int {
	panic("types.Network.WebRequestHeaders is not implemented")
}

func (self NetworkStub) SocketCreate(flags Uint) Int {
	panic("types.Network.SocketCreate is not implemented")
}

func (self NetworkStub) SocketConnect(socket Int, server string, port, timeout Uint) bool {
	panic("types.Network.SocketConnect is not implemented")
}

func (self NetworkStub) SocketClose(socket Int) bool {
	panic("types.Network.SocketClose is not implemented")
}

func (self NetworkStub) SocketIsConnected(socket Int) bool {
	panic("types.Network.SocketIsConnected is not implemented")
}

func (self NetworkStub) SocketIsReadable(socket Int) Uint {
	panic("types.Network.SocketIsReadable is not implemented")
}

func (self NetworkStub) SocketIsWritable(socket Int) bool {
	panic("types.Network.SocketIsWritable is not implemented")
}

func (self NetworkStub) SocketTimeouts(socket Int, timeoutSend, timeoutReceive Uint) bool {
	panic("types.Network.SocketTimeouts is not implemented")
}

func (self NetworkStub) SocketRead(socket Int, buffer *[]Uchar, maxlen, timeout Uint) Int {
	panic("types.Network.SocketRead is not implemented")
}

func (self NetworkStub) SocketSend(socket Int, buffer []Uchar, maxlen Uint) Int {
	panic("types.Network.SocketSend is not implemented")
}

func (self NetworkStub) SocketTlsHandshake(socket Int, host string) bool {
	panic("types.Network.SocketTlsHandshake is not implemented")
}

func (self NetworkStub) SocketTlsCertificate(socket Int,
	subject, issuer, serial, thumbprint *string, expiration *Datetime) Int {
	panic("types.Network.SocketTlsCertificate is not implemented")
}

func (self NetworkStub) SocketTlsRead(socket Int, buffer *[]Uchar, maxlen Uint) Int {
	panic("types.Network.SocketTlsRead is not implemented")
}

func (self NetworkStub) SocketTlsReadAvailable(socket Int, buffer *[]Uchar, maxlen Uint) Int {
	panic("types.Network.SocketTlsReadAvailable is not implemented")
}

func (self NetworkStub) SocketTlsSend(socket Int, buffer []Uchar, bufferlen Uint) Int {
	panic("types.Network.SocketTlsSend is not implemented")
}
