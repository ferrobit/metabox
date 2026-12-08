package synapse

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/quote"
)

type testMode int
type testPlainMode int

type testBlock[T any] struct {
	Conf struct {
		Capacity int `default:"8" min:"1" max:"64"`
		count    int
	}
	In struct {
		In *T
	}
	Out struct {
		Out T
	}
}

type testConf[C any] struct {
	Conf C
}

type testKinds struct {
	Count  uint     `default:"0x10"`
	Ratio  float64  `default:"0.5"`
	Shown  bool     `default:"true"`
	Title  string   `default:"wave"`
	Mode   testMode `default:"fast" choices:"slow,fast"`
	Period Period   `default:"1m"`
	Speed  testMode
}

type testPlain struct {
}

type testChecked struct {
	Conf struct {
		Count  int      `default:"2" min:"1" max:"4"`
		Ratio  float64  `default:"0.5" min:"0"`
		Mode   testMode `default:"slow" choices:"slow,fast"`
		Period Period   `default:"1m" min:"1s"`
		Title  string
	}
	In struct {
		In    *Double
		Other *Double `optional:"true"`
	}
}

type testSource struct {
	In  int
	Out struct {
		Out Double
	}
}

const (
	testModeSlow testMode = iota
	testModeFast
	testModeAuto
)

func (self testMode) Choices() []string {
	return []string{"slow", "fast", "auto"}
}

func (self testMode) MarshalText() ([]byte, error) {
	return MarshalChoice(self)
}

func (self *testMode) UnmarshalText(text []byte) error {
	return UnmarshalChoice(self, text)
}

func (self testPlainMode) Choices() []string {
	return []string{"one"}
}

func (self *testBlock[T]) Init(init *Init) error {
	return nil
}

func (self *testBlock[T]) Run() error {
	self.Conf.count++
	return nil
}

func (self *testConf[C]) Init(init *Init) error {
	return nil
}

func (self *testConf[C]) Run() error {
	return nil
}

func (self *testChecked) Init(init *Init) error {
	return nil
}

func (self *testChecked) Run() error {
	return nil
}

func (self *testSource) Init(init *Init) error {
	return nil
}

func (self *testSource) Run() error {
	return nil
}

func (self *testSource) Description() string {
	return "A source of tests."
}

func TestAutoCount_Values(t *testing.T) {
	{
		var count AutoCount
		require.True(t, count.Auto())
		require.Equal(t, 512, count.Resolve(0, 512))
		require.Equal(t, 300, count.Resolve(300, 512))
		count = 100
		require.False(t, count.Auto())
		require.Equal(t, 300, count.Resolve(300, 512))
		require.Equal(t, 100, count.Resolve(0, 512))
		require.Equal(t, 100, count.Resolve(50, 512))
	}
	{
		var conf struct {
			Points AutoCount
			Waves  AutoCount
			Limit  AutoCount
		}
		require.NoError(t, json.Unmarshal([]byte(`{"Points":"auto","Waves":64,"Limit":"128"}`),
			&conf))
		require.Equal(t, []AutoCount{0, 64, 128}, []AutoCount{conf.Points, conf.Waves, conf.Limit})
		data, err := json.Marshal(conf)
		require.NoError(t, err)
		require.Equal(t, `{"Points":"auto","Waves":64,"Limit":128}`, string(data))
		require.NoError(t, json.Unmarshal([]byte(`{"Waves":null}`), &conf))
		require.Equal(t, AutoCount(64), conf.Waves)
		require.ErrorContains(t, json.Unmarshal([]byte(`{"Points":"many"}`), &conf),
			`cannot parse "many" as count`)
		require.ErrorContains(t, json.Unmarshal([]byte(`{"Points":0}`), &conf), "invalid count (0)")
	}
	{
		block := &testConf[struct {
			Points AutoCount `default:"auto" min:"2" max:"8"`
		}]{}
		require.NoError(t, ResetConf(block))
		require.True(t, block.Conf.Points.Auto())
		require.NoError(t, CheckBlock(block))
		block.Conf.Points = 9
		require.ErrorContains(t, CheckBlock(block), "value (9) is more than 8")
	}
}

func TestAutoPeriod_Values(t *testing.T) {
	{
		var period AutoPeriod
		require.True(t, period.Auto())
		span := quote.NewPeriod(60000000)
		require.Equal(t, span, period.Resolve(span))
		period = NewAutoPeriod(1000000)
		require.False(t, period.Auto())
		require.Equal(t, quote.NewPeriod(1000000), period.Resolve(span))
	}
	{
		var conf struct {
			Short AutoPeriod
			Long  AutoPeriod
		}
		require.NoError(t, json.Unmarshal([]byte(`{"Short":"auto","Long":"20m"}`), &conf))
		require.True(t, conf.Short.Auto())
		require.Equal(t, uint64(1200000000), conf.Long.Microsecond())
		data, err := json.Marshal(conf)
		require.NoError(t, err)
		require.Equal(t, `{"Short":"auto","Long":"20m"}`, string(data))
		require.ErrorContains(t, json.Unmarshal([]byte(`{"Short":"soon"}`), &conf),
			`cannot parse "soon" as period`)
	}
	{
		block := &testConf[struct {
			Period AutoPeriod `default:"auto" min:"1s"`
		}]{}
		require.NoError(t, ResetConf(block))
		require.True(t, block.Conf.Period.Auto())
		require.NoError(t, CheckBlock(block))
		block.Conf.Period = NewAutoPeriod(500000)
		require.ErrorContains(t, CheckBlock(block), "is less than 1s")
	}
	{
		var conf struct {
			Short AutoPeriod
			Long  AutoPeriod
		}
		require.NoError(t, json.Unmarshal([]byte(`{"Short":"1d 12h","Long":"336h"}`), &conf))
		require.Equal(t, uint64(129600000000), conf.Short.Microsecond())
		require.Equal(t, uint64(1209600000000), conf.Long.Microsecond())
		data, err := json.Marshal(conf)
		require.NoError(t, err)
		require.Equal(t, `{"Short":"1d12h","Long":"2w"}`, string(data))
		require.ErrorContains(t, json.Unmarshal([]byte(`{"Long":"1mo"}`), &conf),
			"unknown unit 'mo'")
	}
	{
		block := &testConf[struct {
			Period AutoPeriod `default:"1w" min:"1d" max:"2w"`
		}]{}
		require.NoError(t, ResetConf(block))
		require.Equal(t, uint64(604800000000), block.Conf.Period.Microsecond())
		require.NoError(t, CheckBlock(block))
		block.Conf.Period = NewAutoPeriod(3 * 604800000000)
		require.ErrorContains(t, CheckBlock(block), "is more than 2w")
		block.Conf.Period = NewAutoPeriod(3600000000)
		require.ErrorContains(t, CheckBlock(block), "is less than 1d")
	}
}

func TestBlockName_Generic(t *testing.T) {
	require.Equal(t, "synapse.testBlock[quote.Double]",
		BlockName(reflect.TypeFor[testBlock[Double]]()))
	require.Equal(t, "synapse.testPlain", BlockName(reflect.TypeFor[testPlain]()))
	require.Equal(t, "int", BlockName(reflect.TypeFor[int]()))
}

func TestCheckBlock_Values(t *testing.T) {
	value := Double(1)
	block := &testChecked{}
	require.NoError(t, ResetConf(block))
	require.ErrorContains(t, CheckBlock(block), "synapse.CheckBlock failed")
	require.ErrorContains(t, CheckBlock(block), "unexpected <nil> input 'In'")
	block.In.In = &value
	require.NoError(t, CheckBlock(block))
	{
		block.Conf.Count = 0
		require.ErrorContains(t, CheckBlock(block), "invalid configuration 'Count'")
		require.ErrorContains(t, CheckBlock(block), "value (0) is less than 1")
		block.Conf.Count = 5
		require.ErrorContains(t, CheckBlock(block), "value (5) is more than 4")
		block.Conf.Count = 4
	}
	{
		block.Conf.Ratio = math.NaN()
		require.ErrorContains(t, CheckBlock(block), "invalid configuration 'Ratio'")
		require.ErrorContains(t, CheckBlock(block), "value is not a number")
		block.Conf.Ratio = 0
	}
	{
		block.Conf.Mode = testModeAuto
		require.ErrorContains(t, CheckBlock(block), "'auto' is not one of 'slow,fast'")
		block.Conf.Mode = testMode(7)
		require.ErrorContains(t, CheckBlock(block), "invalid synapse.testMode (7)")
		block.Conf.Mode = testModeFast
	}
	{
		block.Conf.Period = quote.NewPeriod(999999)
		require.ErrorContains(t, CheckBlock(block), "invalid configuration 'Period'")
		require.ErrorContains(t, CheckBlock(block), "is less than 1s")
		block.Conf.Period = quote.NewPeriod(1000000)
	}
	require.NoError(t, CheckBlock(block))
	require.NoError(t, CheckBlock(&testSource{}))
	require.NoError(t, CheckBlock(&testConf[int]{}))
	require.ErrorContains(t, CheckBlock(&testConf[struct {
		Title string `min:"a"`
	}]{}), "unexpected bounds of 'string'")
	require.ErrorContains(t, CheckBlock(&testConf[struct {
		Count int `max:"lots"`
	}]{}), "failed to parse max 'lots'")
}

func TestCheckSchemeName_Values(t *testing.T) {
	require.NoError(t, CheckSchemeName("Minimax 2.0_fast-1"))
	require.ErrorContains(t, CheckSchemeName(""), "invalid scheme name ''")
	require.Error(t, CheckSchemeName(" padded"))
	require.Error(t, CheckSchemeName(".hidden"))
	require.Error(t, CheckSchemeName("a/b"))
	require.Error(t, CheckSchemeName("тест"))
	require.Error(t, CheckSchemeName(string(make([]byte, SchemeNameLimit+1))))
}

func TestMarshalChoice_Values(t *testing.T) {
	{
		data, err := MarshalChoice(testModeFast)
		require.NoError(t, err)
		require.Equal(t, "fast", string(data))
		_, err = MarshalChoice(testMode(3))
		require.ErrorContains(t, err, "invalid synapse.testMode (3)")
		_, err = MarshalChoice(testMode(-1))
		require.ErrorContains(t, err, "invalid synapse.testMode (-1)")
	}
	{
		var mode testMode
		require.NoError(t, UnmarshalChoice(&mode, []byte("auto")))
		require.Equal(t, testModeAuto, mode)
		require.ErrorContains(t, UnmarshalChoice(&mode, []byte("never")),
			"unknown synapse.testMode 'never'")
		require.Equal(t, testModeAuto, mode)
	}
}

func TestNewRegistry_Errors(t *testing.T) {
	{
		_, err := NewRegistry(nil)
		require.ErrorContains(t, err, "unexpected <nil> block type")
	}
	{
		_, err := NewRegistry(reflect.TypeFor[*testBlock[Double]]())
		require.ErrorContains(t, err, "unexpected block kind 'ptr'")
	}
	{
		_, err := NewRegistry(reflect.TypeFor[testPlain]())
		require.ErrorContains(t, err, "failed to register block 'synapse.testPlain'")
		require.ErrorContains(t, err, "block interface is not implemented")
	}
	{
		_, err := NewRegistry(reflect.TypeFor[testBlock[Double]](),
			reflect.TypeFor[testBlock[Double]]())
		require.ErrorContains(t, err, "block 'synapse.testBlock[quote.Double]' is already registered")
	}
	{
		_, err := NewRegistry(reflect.TypeFor[testConf[struct {
			Count int `default:"many"`
		}]]())
		require.ErrorContains(t, err, "failed to read configuration defaults")
		require.ErrorContains(t, err, `cannot parse "many" as int`)
	}
	{
		_, err := NewRegistry(reflect.TypeFor[testConf[struct {
			Count int `min:"few"`
		}]]())
		require.ErrorContains(t, err, "failed to read configuration tags")
		require.ErrorContains(t, err, "failed to parse min of 'Count'")
	}
	{
		_, err := NewRegistry(reflect.TypeFor[testConf[struct {
			Count int `max:"lots"`
		}]]())
		require.ErrorContains(t, err, "failed to parse max of 'Count'")
	}
	{
		_, err := NewRegistry(reflect.TypeFor[testConf[struct {
			Count int `choices:"one,two"`
		}]]())
		require.ErrorContains(t, err, "unexpected choices of 'Count'")
	}
	{
		_, err := NewRegistry(reflect.TypeFor[testConf[struct {
			Mode testMode `choices:"slow,never"`
		}]]())
		require.ErrorContains(t, err, "unknown choice 'never' of 'Mode'")
	}
	{
		_, err := NewRegistry(reflect.TypeFor[testConf[struct {
			Mode testMode `default:"auto" choices:"slow,fast"`
		}]]())
		require.ErrorContains(t, err, "default 'auto' of 'Mode' is not a choice")
	}
	{
		_, err := NewRegistry(reflect.TypeFor[testConf[struct {
			Mode testPlainMode
		}]]())
		require.ErrorContains(t, err, "choices of 'Mode' are not marshaled as text")
	}
	{
		_, err := NewRegistry(reflect.TypeFor[testConf[struct {
			List []int `default:"1"`
		}]]())
		require.ErrorContains(t, err, "unsupported type '[]int'")
	}
}

func TestReadDefaults_File(t *testing.T) {
	{
		values, err := ReadDefaults("")
		require.NoError(t, err)
		require.Empty(t, values)
		require.NoError(t, WriteDefaults("", values))
	}
	{
		path := filepath.Join(t.TempDir(), "synapse", "defaults.json")
		values, err := ReadDefaults(path)
		require.NoError(t, err)
		require.Empty(t, values)
		values["transform.Fourier"] = json.RawMessage(`{"Waves":128}`)
		require.NoError(t, WriteDefaults(path, values))
		result, err := ReadDefaults(path)
		require.NoError(t, err)
		require.JSONEq(t, `{"Waves":128}`, string(result["transform.Fourier"]))
		require.NoError(t, os.WriteFile(path, []byte("{"), 0o644))
		_, err = ReadDefaults(path)
		require.ErrorContains(t, err, "failed to decode")
		_, err = ReadDefaults(filepath.Dir(path))
		require.ErrorContains(t, err, "failed to read")
		require.ErrorContains(t, WriteDefaults(path, map[string]json.RawMessage{
			"bad": json.RawMessage("{")}), "failed to encode")
		require.ErrorContains(t, WriteDefaults(filepath.Join(path, "defaults.json"), values),
			"failed to create folder")
		require.NoError(t, os.Mkdir(path+".tmp", 0o755))
		require.ErrorContains(t, WriteDefaults(path, values), "failed to write")
	}
}

func TestReadSchemes_Folder(t *testing.T) {
	{
		result, err := ReadSchemes("")
		require.NoError(t, err)
		require.Empty(t, result)
		result, err = ReadSchemes(filepath.Join(t.TempDir(), "missing"))
		require.NoError(t, err)
		require.Empty(t, result)
	}
	{
		folder := filepath.Join(t.TempDir(), "schemes")
		scheme := Scheme{Blocks: []SchemeBlock{{ID: "bid1", Block: "market.Bid", Type: "market.Bid"},
			{ID: "history1", Block: "series.History", Conf: json.RawMessage(`{"Capacity":16}`),
				X: 10, Y: 20}},
			Links: []SchemeLink{{From: "bid1.Out.Bid", To: "history1.In.In"}}}
		require.NoError(t, WriteScheme(folder, "first", scheme))
		require.NoError(t, WriteScheme(folder, "empty", Scheme{}))
		require.NoError(t, os.WriteFile(filepath.Join(folder, "notes.txt"), []byte("x"), 0o644))
		require.NoError(t, os.Mkdir(filepath.Join(folder, "dir.json"), 0o755))
		result, err := ReadSchemes(folder)
		require.NoError(t, err)
		require.Len(t, result, 2)
		require.Equal(t, "empty", result[0].Name)
		require.Equal(t, 0, result[0].Blocks)
		require.Equal(t, "first", result[1].Name)
		require.Equal(t, 2, result[1].Blocks)
		require.Positive(t, result[1].Modified)
		loaded, err := ReadScheme(folder, "first")
		require.NoError(t, err)
		expected, err := json.Marshal(scheme)
		require.NoError(t, err)
		actual, err := json.Marshal(loaded)
		require.NoError(t, err)
		require.JSONEq(t, string(expected), string(actual))
		loaded, err = ReadScheme(folder, "empty")
		require.NoError(t, err)
		require.Equal(t, Scheme{Blocks: []SchemeBlock{}, Links: []SchemeLink{}}, loaded)
		data, err := os.ReadFile(filepath.Join(folder, "empty.json"))
		require.NoError(t, err)
		require.Equal(t, "{\n\t\"blocks\": [],\n\t\"links\": []\n}\n", string(data))
		require.NoError(t, RemoveScheme(folder, "empty"))
		require.ErrorIs(t, RemoveScheme(folder, "empty"), os.ErrNotExist)
		_, err = ReadScheme(folder, "empty")
		require.ErrorIs(t, err, os.ErrNotExist)
		require.Error(t, RemoveScheme(folder, ""))
	}
	{
		folder := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(folder, "broken.json"), []byte("{"), 0o644))
		_, err := ReadSchemes(folder)
		require.ErrorContains(t, err, "failed to parse scheme 'broken'")
		require.NoError(t, os.WriteFile(filepath.Join(folder, "broken.json"),
			[]byte(`{"blocks":[{"id":"","block":"market.Bid"}]}`), 0o644))
		_, err = ReadSchemes(folder)
		require.ErrorContains(t, err, "failed to check scheme 'broken'")
		_, err = ReadScheme(folder, "../broken")
		require.ErrorContains(t, err, "invalid scheme name")
		file := filepath.Join(folder, "file")
		require.NoError(t, os.WriteFile(file, nil, 0o644))
		_, err = ReadSchemes(file)
		require.ErrorContains(t, err, "failed to read scheme folder")
	}
}

func TestRegistry_Catalog(t *testing.T) {
	{
		registry, err := NewRegistry(reflect.TypeFor[testBlock[Double]](),
			reflect.TypeFor[testSource](), reflect.TypeFor[testBlock[Point]]())
		require.NoError(t, err)
		require.NoError(t, registry.SetDefaults("synapse.testBlock", json.RawMessage(`{"Capacity":16}`)))
		capacity := CatalogField{Name: "Capacity", Type: "int", Kind: "int",
			Default: json.RawMessage("16"), Factory: json.RawMessage("8"), Min: json.RawMessage("1"),
			Max: json.RawMessage("64")}
		catalog, err := registry.Catalog()
		require.NoError(t, err)
		require.Equal(t, []CatalogBlock{
			{Group: "synapse", Name: "testBlock", Variants: []CatalogVariant{
				{Type: "synapse.testBlock[quote.Double]", Conf: []CatalogField{capacity},
					In:  []CatalogField{{Name: "In", Type: "*quote.Double", Kind: "ptr"}},
					Out: []CatalogField{{Name: "Out", Type: "quote.Double", Kind: "float64"}}},
				{Type: "synapse.testBlock[quote.Point]", Conf: []CatalogField{capacity},
					In:  []CatalogField{{Name: "In", Type: "*quote.Point", Kind: "ptr"}},
					Out: []CatalogField{{Name: "Out", Type: "quote.Point", Kind: "struct"}}}}},
			{Group: "synapse", Name: "testSource", Description: "A source of tests.",
				Variants: []CatalogVariant{{Type: "synapse.testSource", Conf: []CatalogField{},
					In:  []CatalogField{},
					Out: []CatalogField{{Name: "Out", Type: "quote.Double", Kind: "float64"}}}}},
		}, catalog)
	}
	{
		registry, err := NewRegistry(reflect.TypeFor[testConf[testKinds]]())
		require.NoError(t, err)
		catalog, err := registry.Catalog()
		require.NoError(t, err)
		conf := catalog[0].Variants[0].Conf
		require.Len(t, conf, 7)
		require.Equal(t, "16", string(conf[0].Default))
		require.Equal(t, []string{"slow", "fast"}, conf[4].Choices)
		require.Equal(t, `"fast"`, string(conf[4].Default))
		require.Equal(t, `"1m"`, string(conf[5].Default))
		require.Equal(t, []string{"slow", "fast", "auto"}, conf[6].Choices)
		require.Equal(t, `"slow"`, string(conf[6].Factory))
	}
	{
		registry, err := NewRegistry()
		require.NoError(t, err)
		catalog, err := registry.Catalog()
		require.NoError(t, err)
		require.Equal(t, []CatalogBlock{}, catalog)
	}
}

func TestRegistry_Create(t *testing.T) {
	registry, err := NewRegistry(reflect.TypeFor[testBlock[Double]](),
		reflect.TypeFor[testBlock[Point]]())
	require.NoError(t, err)
	require.Equal(t, []reflect.Type{reflect.TypeFor[testBlock[Double]](),
		reflect.TypeFor[testBlock[Point]]()}, registry.Classes())
	{
		class, ok := registry.Find("synapse.testBlock[quote.Point]")
		require.True(t, ok)
		require.Equal(t, reflect.TypeFor[testBlock[Point]](), class)
	}
	{
		_, ok := registry.Find("synapse.testBlock[quote.Tick]")
		require.False(t, ok)
	}
	{
		block, err := registry.Create("synapse.testBlock[quote.Double]")
		require.NoError(t, err)
		require.IsType(t, &testBlock[Double]{}, block)
		require.Equal(t, 8, block.(*testBlock[Double]).Conf.Capacity)
		require.NoError(t, block.Init(nil))
		require.NoError(t, block.Run())
	}
	{
		_, err := registry.Create("synapse.testBlock[quote.Tick]")
		require.ErrorContains(t, err, "unknown block 'synapse.testBlock[quote.Tick]'")
	}
	{
		registry.defaults["synapse.testBlock"] = json.RawMessage(`{"Capacity":"x"}`)
		_, err := registry.Create("synapse.testBlock[quote.Double]")
		require.ErrorContains(t, err, "failed to create block 'synapse.testBlock[quote.Double]'")
		_, err = registry.Catalog()
		require.ErrorContains(t, err, "failed to describe block 'synapse.testBlock[quote.Double]'")
	}
}

func TestRegistry_SetDefaults(t *testing.T) {
	registry, err := NewRegistry(reflect.TypeFor[testBlock[Double]](),
		reflect.TypeFor[testSource]())
	require.NoError(t, err)
	{
		require.ErrorContains(t, registry.SetDefaults("synapse.testGone", nil),
			"unknown block 'synapse.testGone'")
		require.ErrorContains(t, registry.SetDefaults("synapse.testBlock",
			json.RawMessage(`{"Capacity":"x"}`)), "failed to set defaults of block")
		require.ErrorContains(t, registry.SetDefaults("synapse.testSource", json.RawMessage(`{}`)),
			"block has no configuration")
		require.ErrorContains(t, registry.SetDefaults("synapse.testBlock",
			json.RawMessage(`{"Capacity":65}`)), "failed to check defaults of block")
		require.Empty(t, registry.Defaults())
	}
	{
		require.NoError(t, registry.LoadDefaults(map[string]json.RawMessage{
			"synapse.testGone":  json.RawMessage(`{"Size":1}`),
			"synapse.testBlock": json.RawMessage(`{"Capacity":32}`)}))
		require.Len(t, registry.Defaults(), 2)
		block, err := registry.Create("synapse.testBlock[quote.Double]")
		require.NoError(t, err)
		require.Equal(t, 32, block.(*testBlock[Double]).Conf.Capacity)
		require.NoError(t, registry.SetDefaults("synapse.testBlock", nil))
		require.Len(t, registry.Defaults(), 1)
		block, err = registry.Create("synapse.testBlock[quote.Double]")
		require.NoError(t, err)
		require.Equal(t, 8, block.(*testBlock[Double]).Conf.Capacity)
	}
	{
		require.ErrorContains(t, registry.LoadDefaults(map[string]json.RawMessage{
			"synapse.testBlock": json.RawMessage(`{"Capacity":[]}`)}), "failed to set defaults")
	}
}

func TestResetConf_Kinds(t *testing.T) {
	{
		block := &testConf[testKinds]{}
		block.Conf.Count = 3
		require.NoError(t, ResetConf(block))
		require.Equal(t, testKinds{Count: 16, Ratio: 0.5, Shown: true, Title: "wave",
			Mode: testModeFast, Period: quote.NewPeriod(60000000)}, block.Conf)
	}
	{
		require.NoError(t, ResetConf(&testSource{}))
		err := ResetConf(&testConf[struct {
			Count uint `default:"-1"`
		}]{})
		require.ErrorContains(t, err, "synapse.ResetConf failed")
		require.ErrorContains(t, err, "failed to parse default of 'Count'")
		require.ErrorContains(t, ResetConf(&testConf[struct {
			Ratio float64 `default:"half"`
		}]{}), `cannot parse "half" as float64`)
		require.ErrorContains(t, ResetConf(&testConf[struct {
			Shown bool `default:"maybe"`
		}]{}), `cannot parse "maybe" as bool`)
		require.ErrorContains(t, ResetConf(&testConf[struct {
			Mode testMode `default:"never"`
		}]{}), "unknown synapse.testMode 'never'")
	}
}

func TestRunOrder_Loop(t *testing.T) {
	blocks := []SchemeBlock{{ID: "c", Block: "x.C"}, {ID: "b", Block: "x.B"}, {ID: "a", Block: "x.A"}}
	{
		order, err := runOrder(Scheme{Blocks: blocks, Links: []SchemeLink{
			{From: "a.Out.Out", To: "c.In.In"}, {From: "b.Out.Out", To: "c.In.Other"}}})
		require.NoError(t, err)
		require.Equal(t, []string{"b", "a", "c"}, order)
	}
	{
		_, err := runOrder(Scheme{Blocks: blocks, Links: []SchemeLink{
			{From: "a.Out.Out", To: "b.In.In"}, {From: "b.Out.Out", To: "a.In.In"}}})
		require.ErrorContains(t, err, "scheme has a loop through block 'b'")
	}
}

func TestScheme_Check(t *testing.T) {
	blocks := []SchemeBlock{{ID: "bid1", Block: "market.Bid"},
		{ID: "history1", Block: "series.History"}}
	{
		scheme := Scheme{Blocks: blocks, Links: []SchemeLink{{From: "bid1.Out.Bid",
			To: "history1.In.In"}}}
		require.NoError(t, scheme.Check())
	}
	{
		scheme := Scheme{Blocks: []SchemeBlock{{ID: "a.b", Block: "market.Bid"}}}
		require.ErrorContains(t, scheme.Check(), "invalid identity 'a.b' of block 0")
		scheme = Scheme{Blocks: []SchemeBlock{{ID: "bid1", Block: "market.Bid"},
			{ID: "bid1", Block: "market.Bid"}}}
		require.ErrorContains(t, scheme.Check(), "duplicate block 'bid1'")
		scheme = Scheme{Blocks: []SchemeBlock{{ID: "bid1"}}}
		require.ErrorContains(t, scheme.Check(), "unexpected empty name of block 'bid1'")
	}
	{
		scheme := Scheme{Blocks: blocks, Links: []SchemeLink{{From: "bid1.Out", To: "history1.In.In"}}}
		require.ErrorContains(t, scheme.Check(), "invalid port 'bid1.Out'")
		scheme.Links = []SchemeLink{{From: "bid1.In.Bid", To: "history1.In.In"}}
		require.ErrorContains(t, scheme.Check(), "unexpected port group 'In'")
		scheme.Links = []SchemeLink{{From: "bid1.Out.Bid", To: "gone.In.In"}}
		require.ErrorContains(t, scheme.Check(), "failed to check link 'gone.In.In'")
		require.ErrorContains(t, scheme.Check(), "unknown block 'gone'")
		scheme.Links = []SchemeLink{{From: "bid1.Out.Bid", To: "history1.In.In"},
			{From: "bid1.Out.Bid", To: "history1.In.In"}}
		require.ErrorContains(t, scheme.Check(), "input 'history1.In.In' has more than one link")
	}
}

func TestStateOf_Kinds(t *testing.T) {
	type deep struct {
		Deeper struct {
			Deepest struct {
				Value int
			}
		}
	}
	link, mode := Double(2), testMode(1)
	value := struct {
		Flag   bool
		Count  int
		Size   uint
		Name   string
		Span   Period
		Wave   complex128
		Mode   testMode
		Bad    testMode
		List   []int
		Link   *Double
		Empty  *Double
		Inner  struct{ Deep deep }
		Func   func()
		Last   Double
		hidden int
	}{Flag: true, Count: -2, Size: 3, Name: "x", Span: quote.NewPeriod(1500000), Wave: 3 + 4i,
		Mode: mode, Bad: 7, List: []int{1, 2}, Link: &link, Last: Double(math.Inf(1)), hidden: 1}
	require.Equal(t, map[string]any{"Flag": true, "Count": int64(-2), "Size": uint64(3), "Name": "x",
		"Span": 1.5, "Wave": 5.0, "Mode": "fast", "Bad": nil, "List": map[string]any{"length": 2},
		"Link": 2.0, "Empty": nil, "Inner": map[string]any{"Deep": map[string]any{
			"Deeper": map[string]any{"Deepest": nil}}}, "Func": nil, "Last": nil},
		stateOf(reflect.ValueOf(value), 0))
	array, err := NewArray[Wave](2)
	require.NoError(t, err)
	array.Push(Wave{Period: quote.NewPeriod(2000000), Value: -1})
	require.Equal(t, map[string]any{"length": 1, "capacity": 2, "pushed": uint64(1),
		"first": map[string]any{"Period": 2.0, "Value": 1.0},
		"last":  map[string]any{"Period": 2.0, "Value": 1.0}},
		stateOf(reflect.ValueOf(&array).Elem(), 0))
	require.Nil(t, stateOf(reflect.Value{}, 0))
}

func TestTypeName_Series(t *testing.T) {
	require.Equal(t, "[]Point", TypeName(reflect.TypeFor[Array[Point]]()))
	require.Equal(t, "[]Wave", TypeName(reflect.TypeFor[*Array[Wave]]()))
	require.Equal(t, "[][]Double", TypeName(reflect.TypeFor[Array[Array[Double]]]()))
	require.Equal(t, "testBlock[[]Point]", TypeName(reflect.TypeFor[testBlock[Array[Point]]]()))
	require.Equal(t, "testBlock[Double]", TypeName(reflect.TypeFor[*testBlock[Double]]()))
	require.Equal(t, "Point", TypeName(reflect.TypeFor[*Point]()))
	require.Equal(t, "[]int", TypeName(reflect.TypeFor[[]int]()))
	require.Equal(t, "map[string]int", TypeName(reflect.TypeFor[map[string]int]()))
}

func TestWriteScheme_Errors(t *testing.T) {
	folder := t.TempDir()
	require.ErrorContains(t, WriteScheme("", "first", Scheme{}), "unexpected empty scheme folder")
	require.ErrorContains(t, WriteScheme(folder, "a/b", Scheme{}), "invalid scheme name 'a/b'")
	require.ErrorContains(t, WriteScheme(folder, "first", Scheme{Blocks: []SchemeBlock{{ID: "x"}}}),
		"failed to check scheme 'first'")
	require.ErrorContains(t, WriteScheme(folder, "first", Scheme{Blocks: []SchemeBlock{{ID: "x",
		Block: "market.Bid", Conf: json.RawMessage("{")}}}), "failed to encode scheme 'first'")
	file := filepath.Join(folder, "file")
	require.NoError(t, os.WriteFile(file, nil, 0o644))
	require.ErrorContains(t, WriteScheme(filepath.Join(file, "schemes"), "first", Scheme{}),
		"failed to create scheme folder")
	require.NoError(t, os.Mkdir(filepath.Join(folder, "taken.json"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "taken.json", "x"), nil, 0o644))
	require.ErrorContains(t, WriteScheme(folder, "taken", Scheme{}),
		"failed to replace scheme 'taken'")
}
