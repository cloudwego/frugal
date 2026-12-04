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
	"reflect"
	"testing"
)

func TestPrimitiveMapFastPaths(t *testing.T) {
	type key string
	type value int64
	type namedMap map[string]int64
	type fixture struct {
		Integers map[string]int64  `frugal:"1,default,map<string:i64>"`
		Strings  map[string]string `frugal:"2,default,map<string:string>"`
		Named    namedMap          `frugal:"3,default,map<string:i64>"`
		Aliases  map[key]value     `frugal:"4,default,map<string:i64>"`
	}
	cases := []*fixture{
		{},
		{Integers: map[string]int64{}, Strings: map[string]string{}, Named: namedMap{}, Aliases: map[key]value{}},
		{
			Integers: map[string]int64{"": 0, "negative": -1, "maximum": 1<<63 - 1, "unicode-中文": -1 << 63},
			Strings:  map[string]string{"": "", "quotes": "\"\\\x00", "unicode": "中文"},
			Named:    namedMap{"named": -42},
			Aliases:  map[key]value{"alias": 7},
		},
	}
	for i, original := range cases {
		encoded, err := Append(nil, original)
		if err != nil {
			t.Fatalf("case %d: encode failed: %v", i, err)
		}
		if size := EncodedSize(original); size != len(encoded) {
			t.Fatalf("case %d: encoded size %d differs from bytes %d", i, size, len(encoded))
		}
		decoded := &fixture{}
		n, err := Decode(encoded, decoded)
		if err != nil || n != len(encoded) {
			t.Fatalf("case %d: decode consumed %d/%d bytes, err %v", i, n, len(encoded), err)
		}
		for _, pair := range [][2]interface{}{{original.Integers, decoded.Integers}, {original.Strings, decoded.Strings}, {original.Named, decoded.Named}, {original.Aliases, decoded.Aliases}} {
			before, after := reflect.ValueOf(pair[0]), reflect.ValueOf(pair[1])
			if before.Len() == 0 && after.Len() == 0 {
				continue
			}
			if !reflect.DeepEqual(pair[0], pair[1]) {
				t.Fatalf("case %d: map changed during round trip: %v != %v", i, pair[0], pair[1])
			}
		}
	}
}
