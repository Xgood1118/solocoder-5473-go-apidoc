package renderer

import (
	"gopkg.in/yaml.v3"
)

func ToYAML(v interface{}) ([]byte, error) {
	return yaml.Marshal(v)
}
