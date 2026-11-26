package metatrader5

type EnumColorFormat Int

type Resources interface {
	ResourceCreate(resource, filepath string) bool
	ResourceCreateData(resource string, data []Uint,
		imgWidth, imgHeight, dataXoffset, dataYoffset, dataWidth Uint, colorFormat EnumColorFormat) bool
	ResourceFree(resource string) bool
	ResourceReadImage(resource string, data *[]Uint, width, height *Uint) bool
	ResourceSave(resource, filename string) bool
	TextSetFont(name string, size Int, flags Uint, orientation Int) bool
	TextGetSize(text string, width, height *Uint) bool
	TextOut(text string, x, y Int, anchor Uint, data *[]Uint, width, height, color Uint,
		colorFormat EnumColorFormat) bool
}

type ResourcesStub struct{}

const (
	ColorFormatXrgbNoalpha EnumColorFormat = iota
	ColorFormatArgbRaw
	ColorFormatArgbNormalize
)

var _ Resources = ResourcesStub{}

func (self ResourcesStub) ResourceCreate(resource, filepath string) bool {
	panic("metatrader5.Resources.ResourceCreate is not implemented")
}

func (self ResourcesStub) ResourceCreateData(resource string, data []Uint,
	imgWidth, imgHeight, dataXoffset, dataYoffset, dataWidth Uint, colorFormat EnumColorFormat) bool {
	panic("metatrader5.Resources.ResourceCreateData is not implemented")
}

func (self ResourcesStub) ResourceFree(resource string) bool {
	panic("metatrader5.Resources.ResourceFree is not implemented")
}

func (self ResourcesStub) ResourceReadImage(resource string, data *[]Uint,
	width, height *Uint) bool {
	panic("metatrader5.Resources.ResourceReadImage is not implemented")
}

func (self ResourcesStub) ResourceSave(resource, filename string) bool {
	panic("metatrader5.Resources.ResourceSave is not implemented")
}

func (self ResourcesStub) TextSetFont(name string, size Int, flags Uint, orientation Int) bool {
	panic("metatrader5.Resources.TextSetFont is not implemented")
}

func (self ResourcesStub) TextGetSize(text string, width, height *Uint) bool {
	panic("metatrader5.Resources.TextGetSize is not implemented")
}

func (self ResourcesStub) TextOut(text string, x, y Int, anchor Uint, data *[]Uint,
	width, height, color Uint, colorFormat EnumColorFormat) bool {
	panic("metatrader5.Resources.TextOut is not implemented")
}
