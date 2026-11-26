package types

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

var _ Resources = ResourcesStub{}

func (self ResourcesStub) ResourceCreate(resource, filepath string) bool {
	panic("types.Resources.ResourceCreate is not implemented")
}

func (self ResourcesStub) ResourceCreateData(resource string, data []Uint,
	imgWidth, imgHeight, dataXoffset, dataYoffset, dataWidth Uint, colorFormat EnumColorFormat) bool {
	panic("types.Resources.ResourceCreateData is not implemented")
}

func (self ResourcesStub) ResourceFree(resource string) bool {
	panic("types.Resources.ResourceFree is not implemented")
}

func (self ResourcesStub) ResourceReadImage(resource string, data *[]Uint,
	width, height *Uint) bool {
	panic("types.Resources.ResourceReadImage is not implemented")
}

func (self ResourcesStub) ResourceSave(resource, filename string) bool {
	panic("types.Resources.ResourceSave is not implemented")
}

func (self ResourcesStub) TextSetFont(name string, size Int, flags Uint, orientation Int) bool {
	panic("types.Resources.TextSetFont is not implemented")
}

func (self ResourcesStub) TextGetSize(text string, width, height *Uint) bool {
	panic("types.Resources.TextGetSize is not implemented")
}

func (self ResourcesStub) TextOut(text string, x, y Int, anchor Uint, data *[]Uint,
	width, height, color Uint, colorFormat EnumColorFormat) bool {
	panic("types.Resources.TextOut is not implemented")
}
