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
