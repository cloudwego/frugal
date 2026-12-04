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

package frugal

import (
	"bytes"
	"reflect"
	"testing"
)

type decodeOwnedFixture struct {
	Text    string            `frugal:"1,default"`
	Binary  []byte            `frugal:"2,default"`
	Strings []string          `frugal:"3,default,list<string>"`
	Map     map[string]string `frugal:"4,default,map<string:string>"`
}

func TestDecodeObjectOwnsPayload(t *testing.T) {
	want := &decodeOwnedFixture{
		Text:    "text-中文",
		Binary:  []byte{0, 1, 2, 255},
		Strings: []string{"first", "second"},
		Map:     map[string]string{"key": "value", "empty": ""},
	}
	wire := make([]byte, EncodedSize(want))
	if _, err := EncodeObject(wire, nil, want); err != nil {
		t.Fatal(err)
	}
	got := &decodeOwnedFixture{}
	if _, err := DecodeObject(wire, got); err != nil {
		t.Fatal(err)
	}
	for i := range wire {
		wire[i] = 0
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("decoded fields changed after input reuse: got %#v, want %#v", got, want)
	}
}

func TestDecodeObjectPreservesNoCopy(t *testing.T) {
	type fixture struct {
		Owned    string `frugal:"1,default,string"`
		Borrowed string `frugal:"2,default,string,nocopy"`
	}
	want := &fixture{Owned: "owned", Borrowed: "borrowed"}
	wire := make([]byte, EncodedSize(want))
	if _, err := EncodeObject(wire, nil, want); err != nil {
		t.Fatal(err)
	}
	got := &fixture{}
	if _, err := DecodeObject(wire, got); err != nil {
		t.Fatal(err)
	}
	offset := bytes.Index(wire, []byte(want.Borrowed))
	if offset < 0 {
		t.Fatal("encoded nocopy field not found")
	}
	wire[offset] = 'B'
	if got.Owned != want.Owned {
		t.Fatalf("owned field changed after input reuse: got %q, want %q", got.Owned, want.Owned)
	}
	if got.Borrowed != "Borrowed" {
		t.Fatalf("nocopy field no longer references input: got %q", got.Borrowed)
	}
}
