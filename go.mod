module orion.io/tools/metabox

go 1.27.4

require (
	github.com/BurntSushi/toml v1.4.0
	github.com/ferrobit/go-setjmp v0.2.0
	github.com/klauspost/compress v1.18.0
	github.com/stretchr/testify v1.12.1
)

require go.yaml.in/yaml/v3 v3.0.5 // indirect

replace github.com/ferrobit/go-setjmp => ./lib/go-setjmp
