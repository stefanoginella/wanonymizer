package rewrite

import (
	"bytes"
	"runtime"
	"strconv"
	"testing"
)

func nestedValue(depth, pad int) []byte {
	file := bytes.Repeat([]byte("x"), pad)
	v := []byte(`a:2:{s:4:"file";s:` + strconv.Itoa(len(file)) + `:"` + string(file) + `";s:10:"image_meta";a:1:{s:6:"credit";s:3:"Bob";}}`)
	for i := 0; i < depth; i++ {
		v = []byte(`s:` + strconv.Itoa(len(v)) + `:"` + string(v) + `";`)
	}
	return v
}

func TestNestedStringAllocRepro(t *testing.T) {
	rules := []Rule{{Path: "image_meta.credit", Replace: func([]byte) []byte { return nil }}}
	for _, depth := range []int{1, 50, 200, 1000} {
		v := nestedValue(depth, 1<<20)
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		out, err := Rewrite(v, rules)
		runtime.ReadMemStats(&b)
		if err != nil {
			t.Fatalf("depth %d: %v", depth, err)
		}
		if bytes.Contains(out, []byte("Bob")) {
			t.Fatalf("depth %d: not replaced", depth)
		}
		alloc := b.TotalAlloc - a.TotalAlloc
		t.Logf("depth %d: value %d bytes, allocated %d MB (%.1fx value)", depth, len(v), alloc>>20, float64(alloc)/float64(len(v)))
		if alloc > uint64(16*len(v)) {
			t.Errorf("depth %d: allocated %d bytes for a %d-byte value", depth, alloc, len(v))
		}
	}
}
