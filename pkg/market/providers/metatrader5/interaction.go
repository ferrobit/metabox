package metatrader5

type EnumMbButtons Int
type EnumMbIcons Int
type EnumMbDefault Int
type EnumMbResult Int

type Interaction interface {
	Print(args ...any)
	PrintFormat(format string, args ...any)
	Printf(format string, args ...any)
	Alert(args ...any)
	Comment(args ...any)
	MessageBox(message, caption string, flags Int) Int
	PlaySound(soundfile string) bool
}

type InteractionStub struct{}

const (
	MbOk                EnumMbButtons = 0x0000
	MbOkcancel          EnumMbButtons = 0x0001
	MbAbortretryignore  EnumMbButtons = 0x0002
	MbYesnocancel       EnumMbButtons = 0x0003
	MbYesno             EnumMbButtons = 0x0004
	MbRetrycancel       EnumMbButtons = 0x0005
	MbCanceltrycontinue EnumMbButtons = 0x0006
	MbHelp              EnumMbButtons = 0x4000
)

const (
	MbIconstop        EnumMbIcons = 0x0010
	MbIconerror       EnumMbIcons = 0x0010
	MbIconhand        EnumMbIcons = 0x0010
	MbIconquestion    EnumMbIcons = 0x0020
	MbIconexclamation EnumMbIcons = 0x0030
	MbIconwarning     EnumMbIcons = 0x0030
	MbIconinformation EnumMbIcons = 0x0040
	MbIconasterisk    EnumMbIcons = 0x0040
)

const (
	MbDefbutton1 EnumMbDefault = 0x0000
	MbDefbutton2 EnumMbDefault = 0x0100
	MbDefbutton3 EnumMbDefault = 0x0200
	MbDefbutton4 EnumMbDefault = 0x0300
)

const (
	Idok       EnumMbResult = 1
	Idcancel   EnumMbResult = 2
	Idabort    EnumMbResult = 3
	Idretry    EnumMbResult = 4
	Idignore   EnumMbResult = 5
	Idyes      EnumMbResult = 6
	Idno       EnumMbResult = 7
	Idtryagain EnumMbResult = 10
	Idcontinue EnumMbResult = 11
)

var _ Interaction = InteractionStub{}

func (self InteractionStub) Print(args ...any) {
	panic("metatrader5.Interaction.Print is not implemented")
}

func (self InteractionStub) PrintFormat(format string, args ...any) {
	panic("metatrader5.Interaction.PrintFormat is not implemented")
}

func (self InteractionStub) Printf(format string, args ...any) {
	panic("metatrader5.Interaction.Printf is not implemented")
}

func (self InteractionStub) Alert(args ...any) {
	panic("metatrader5.Interaction.Alert is not implemented")
}

func (self InteractionStub) Comment(args ...any) {
	panic("metatrader5.Interaction.Comment is not implemented")
}

func (self InteractionStub) MessageBox(message, caption string, flags Int) Int {
	panic("metatrader5.Interaction.MessageBox is not implemented")
}

func (self InteractionStub) PlaySound(soundfile string) bool {
	panic("metatrader5.Interaction.PlaySound is not implemented")
}
