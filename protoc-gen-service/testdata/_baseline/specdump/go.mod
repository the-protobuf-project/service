module specdump

go 1.27.0

require (
	github.com/the-protobuf-project/protokit v1.4.3
	github.com/the-protobuf-project/service v0.0.0
	google.golang.org/protobuf v1.36.12
)

require (
	github.com/the-protobuf-project/store v1.10.1 // indirect
	github.com/the-protobuf-project/store/plugin/entity v0.1.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20261110000943-09e21b237f2c // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/the-protobuf-project/service => ../../../..
