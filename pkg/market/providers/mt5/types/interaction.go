package types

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
	panic("types.Interaction.Print is not implemented")
}

func (self InteractionStub) PrintFormat(format string, args ...any) {
	panic("types.Interaction.PrintFormat is not implemented")
}

func (self InteractionStub) Printf(format string, args ...any) {
	panic("types.Interaction.Printf is not implemented")
}

func (self InteractionStub) Alert(args ...any) {
	panic("types.Interaction.Alert is not implemented")
}

func (self InteractionStub) Comment(args ...any) {
	panic("types.Interaction.Comment is not implemented")
}

func (self InteractionStub) MessageBox(message, caption string, flags Int) Int {
	panic("types.Interaction.MessageBox is not implemented")
}

func (self InteractionStub) PlaySound(soundfile string) bool {
	panic("types.Interaction.PlaySound is not implemented")
}
