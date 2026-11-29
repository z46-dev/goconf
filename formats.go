package goconf

import (
	"encoding/json"
	"os"
	"sync"

	"github.com/BurntSushi/toml"
)

type (
	formatCoderEncoder func(file *os.File, v any, indentation string) (err error)
	formatCoderDecoder func(file *os.File, t any) (err error)
	formatCoder        struct {
		Encode formatCoderEncoder
		Decode formatCoderDecoder
	}
)

var (
	coders map[format]*formatCoder = make(map[format]*formatCoder)
	mu     sync.RWMutex
)

func newCoder(f format, encode formatCoderEncoder, decode formatCoderDecoder) {
	mu.Lock()
	defer mu.Unlock()

	coders[f] = &formatCoder{
		Encode: encode,
		Decode: decode,
	}
}

func coderFor(f format) (coder *formatCoder) {
	mu.RLock()
	defer mu.RUnlock()

	coder, _ = coders[f]
	return
}

func init() {
	newCoder(FormatTOML, func(file *os.File, v any, indentation string) (err error) {
		var encoder *toml.Encoder = toml.NewEncoder(file)
		encoder.Indent = indentation
		err = encoder.Encode(v)
		return
	}, func(file *os.File, t any) (err error) {
		_, err = toml.NewDecoder(file).Decode(t)
		return
	})

	newCoder(FormatJSON, func(file *os.File, v any, indentation string) (err error) {
		var encoder *json.Encoder = json.NewEncoder(file)
		encoder.SetIndent("", indentation)
		err = encoder.Encode(v)
		return
	}, func(file *os.File, t any) (err error) {
		err = json.NewDecoder(file).Decode(t)
		return
	})
}
