package config

import (
	"encoding/json"
	"io"

	"sigs.k8s.io/yaml"
	yaml3 "sigs.k8s.io/yaml/goyaml.v3"
)

// yamlToJSONDecoder reads a stream of YAML documents and decodes each into
// its JSON tags, the behaviour of k8s.io/apimachinery's
// NewYAMLToJSONDecoder.
//
// uss: kept small so the binary does not link k8s.io/apimachinery.
type yamlToJSONDecoder struct{ d *yaml3.Decoder }

func newYAMLToJSONDecoder(r io.Reader) *yamlToJSONDecoder {
	return &yamlToJSONDecoder{d: yaml3.NewDecoder(r)}
}

// Decode returns io.EOF after the last document.
func (y *yamlToJSONDecoder) Decode(v any) error {
	var n yaml3.Node
	if err := y.d.Decode(&n); err != nil {
		return err
	}
	b, err := yaml3.Marshal(&n)
	if err != nil {
		return err
	}
	j, err := yaml.YAMLToJSON(b)
	if err != nil {
		return err
	}
	return json.Unmarshal(j, v)
}
