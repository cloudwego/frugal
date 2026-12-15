/*
 * Copyright 2026 CloudWeGo Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package reflect

import (
	"testing"

	"github.com/cloudwego/frugal/internal/assert"
)

type fuzzStruct struct {
	B              bool                `frugal:"1,default,bool"`
	I              *int64              `frugal:"2,optional,i64"`
	S              string              `frugal:"3,default,string,nocopy"`
	M              map[bool]int32      `frugal:"4,default,map<bool:i32>"`
	L              []int64             `frugal:"5,default,list<i64>"`
	P              []*fuzzStruct       `frugal:"6,default,list<fuzzStruct>"`
	V              map[string][]byte   `frugal:"7,default,map<string:binary>"`
	C              map[string]fuzzLeaf `frugal:"8,default,map<string:fuzzLeaf>"`
	_unknownFields []byte
}

type fuzzLeaf struct {
	S string `frugal:"1,default,string"`
}

// Missing default fields decode to nil containers, which encode as empty ones.
func (v *fuzzStruct) normalizeContainers() {
	if v.M == nil {
		v.M = map[bool]int32{}
	}
	if v.L == nil {
		v.L = []int64{}
	}
	if v.P == nil {
		v.P = []*fuzzStruct{}
	}
	if v.V == nil {
		v.V = map[string][]byte{}
	}
	if v.C == nil {
		v.C = map[string]fuzzLeaf{}
	}
	for _, child := range v.P {
		child.normalizeContainers()
	}
}

type decodeSeed struct {
	name string
	data []byte
	want fuzzStruct
}

func validDecodeSeeds(t testing.TB) []decodeSeed {
	i := int64(42)
	full := fuzzStruct{
		B: true, I: &i, S: "hello", M: map[bool]int32{false: 7, true: 8},
		L: []int64{1, 2}, P: []*fuzzStruct{{S: "nested"}},
		V: map[string][]byte{"a": {1, 2}, "b": {3}},
		C: map[string]fuzzLeaf{"leaf": {S: "value"}},
	}
	full.normalizeContainers()
	b, err := Append(nil, &full)
	assert.Nil(t, err)
	return []decodeSeed{
		{"empty", []byte{0}, fuzzStruct{}},
		{"bool", []byte{byte(tBOOL), 0, 1, 2, 0}, fuzzStruct{}},
		{"nested_unknown", []byte{byte(tLIST), 0, 6, byte(tSTRUCT), 0, 0, 0, 1, byte(tBYTE), 0, 9, 42, 0, 0},
			fuzzStruct{P: []*fuzzStruct{{_unknownFields: []byte{byte(tBYTE), 0, 9, 42}}}}},
		{"bool_key", []byte{byte(tMAP), 0, 4, byte(tBOOL), byte(tI32), 0, 0, 0, 1, 2, 0, 0, 0, 7, 0},
			fuzzStruct{M: map[bool]int32{false: 7}}},
		{"full", b, full},
	}
}

// Unlike arbitrary fuzz inputs, these seeds must decode successfully.
func TestDecodeSeeds(t *testing.T) {
	for _, seed := range validDecodeSeeds(t) {
		t.Run(seed.name, func(t *testing.T) {
			var v fuzzStruct
			n, err := Decode(seed.data, &v)
			assert.Nil(t, err)
			assert.Equal(t, len(seed.data), n)
			assert.DeepEqual(t, seed.want, v)
		})
	}
}

func FuzzDecode(f *testing.F) {
	for _, seed := range validDecodeSeeds(f) {
		f.Add(seed.data)
	}
	f.Add([]byte{})
	f.Add([]byte{byte(tI64), 0, 2})
	f.Add([]byte{byte(tLIST), 0, 5, byte(tI64), 0x7f, 0xff, 0xff, 0xff, 0})
	f.Fuzz(func(t *testing.T, b []byte) {
		var v fuzzStruct
		n, err := Decode(b, &v)
		if n < 0 || n > len(b) {
			t.Fatalf("Decode consumed %d of %d bytes", n, len(b))
		}
		if err != nil {
			return
		}
		encoded, err := Append(nil, &v)
		if err != nil {
			t.Fatal(err)
		}
		if size := EncodedSize(&v); size != len(encoded) {
			t.Fatalf("EncodedSize = %d, encoded length = %d", size, len(encoded))
		}
		var roundTrip fuzzStruct
		n, err = Decode(encoded, &roundTrip)
		if err != nil {
			t.Fatal(err)
		}
		assert.Equal(t, len(encoded), n)
		v.normalizeContainers()
		assert.DeepEqual(t, v, roundTrip)
	})
}
