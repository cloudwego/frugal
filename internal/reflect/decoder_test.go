/*
 * Copyright 2024 CloudWeGo Authors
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
	"bytes"
	"errors"
	"io"
	"math"
	"math/rand"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/cloudwego/frugal/internal/assert"
	"github.com/cloudwego/frugal/internal/defs"
	"github.com/cloudwego/gopkg/protocol/thrift"
)

func init() {
	rand.Seed(time.Now().Unix())
}

func TestDecode(t *testing.T) {
	type testcase struct {
		name   string
		update func(p *TestTypes)
		test   func(t *testing.T, p1 *TestTypes)
	}

	var (
		vInt16   = int16(rand.Uint32() & 0xffff)
		vInt32   = int32(rand.Uint32())
		vInt64   = int64(rand.Uint64())
		vFloat64 = math.Float64frombits(rand.Uint64())
	)

	for math.IsNaN(vFloat64) { // fix test failure
		vFloat64 = math.Float64frombits(rand.Uint64())
	}

	testcases := []testcase{
		{
			name:   "case_default",
			update: func(p0 *TestTypes) {},
			test:   func(t *testing.T, p1 *TestTypes) {},
		},
		{
			name:   "case_bool",
			update: func(p0 *TestTypes) { p0.FBool = true },
			test:   func(t *testing.T, p1 *TestTypes) { assert.Equal(t, true, p1.FBool) },
		},
		{
			name:   "case_string",
			update: func(p0 *TestTypes) { p0.String_ = "hello" },
			test:   func(t *testing.T, p1 *TestTypes) { assert.Equal(t, "hello", p1.String_) },
		},
		{
			name:   "case_byte",
			update: func(p0 *TestTypes) { p0.FByte = 0x55 },
			test:   func(t *testing.T, p1 *TestTypes) { assert.Equal(t, int8(0x55), p1.FByte) },
		},
		{
			name:   "case_int8",
			update: func(p0 *TestTypes) { p0.I8 = 0x55 },
			test:   func(t *testing.T, p1 *TestTypes) { assert.Equal(t, int8(0x55), p1.I8) },
		},
		{
			name:   "case_int16",
			update: func(p0 *TestTypes) { p0.I16 = vInt16 },
			test:   func(t *testing.T, p1 *TestTypes) { assert.Equal(t, vInt16, p1.I16) },
		},
		{
			name:   "case_int32",
			update: func(p0 *TestTypes) { p0.I32 = vInt32 },
			test:   func(t *testing.T, p1 *TestTypes) { assert.Equal(t, vInt32, p1.I32) },
		},
		{
			name:   "case_int64",
			update: func(p0 *TestTypes) { p0.I64 = -vInt64 },
			test:   func(t *testing.T, p1 *TestTypes) { assert.Equal(t, -vInt64, p1.I64) },
		},
		{
			name:   "case_float64",
			update: func(p0 *TestTypes) { p0.Double = vFloat64 },
			test:   func(t *testing.T, p1 *TestTypes) { assert.Equal(t, vFloat64, p1.Double) },
		},
		{
			name:   "case_string_binary",
			update: func(p0 *TestTypes) { p0.String_ = "str"; p0.Binary = []byte{1} },
			test: func(t *testing.T, p1 *TestTypes) {
				assert.Equal(t, "str", p1.String_)
				assert.BytesEqual(t, []byte{1}, p1.Binary)
			},
		},
		{
			name:   "case_zero_len_binary",
			update: func(p0 *TestTypes) { p0.Binary = []byte{} },
			test:   func(t *testing.T, p1 *TestTypes) { assert.BytesEqual(t, []byte{}, p1.Binary) },
		},
		{
			name:   "case_enum",
			update: func(p0 *TestTypes) { p0.Enum = Numberz(vInt32) },
			test:   func(t *testing.T, p1 *TestTypes) { assert.Equal(t, Numberz(vInt32), p1.Enum) },
		},
		{
			name:   "case_typedef",
			update: func(p0 *TestTypes) { p0.UID = vInt64 },
			test:   func(t *testing.T, p1 *TestTypes) { assert.Equal(t, vInt64, p1.UID) },
		},
		{
			name:   "case_struct",
			update: func(p0 *TestTypes) { p0.S = &Msg{Type: vInt32} },
			test:   func(t *testing.T, p1 *TestTypes) { assert.DeepEqual(t, &Msg{Type: vInt32}, p1.S) },
		},
		{
			name: "case_map",
			update: func(p0 *TestTypes) {
				p0.M0 = map[int32]int32{vInt32: vInt32 - 1, 1: 2}
				p0.M1 = map[int32]string{vInt32 - 2: "hello", 1: "2"}
				p0.M2 = map[int32]*Msg{vInt32 - 3: nil, 1: {Type: 2}}
				p0.M3 = map[string]*Msg{"hello": {Type: vInt32 - 4}}
				p0.ML = map[int32][]int32{100: {1, 2, 3}}
				p0.MS = map[int32][]int32{101: {4, 5, 6}}
			},
			test: func(t *testing.T, p1 *TestTypes) {
				assert.DeepEqual(t, map[int32]int32{vInt32: vInt32 - 1, 1: 2}, p1.M0)
				assert.DeepEqual(t, map[int32]string{vInt32 - 2: "hello", 1: "2"}, p1.M1)
				assert.DeepEqual(t, map[int32]*Msg{vInt32 - 3: {}, 1: {Type: 2}}, p1.M2)
				assert.DeepEqual(t, map[string]*Msg{"hello": {Type: vInt32 - 4}}, p1.M3)
				assert.DeepEqual(t, map[int32][]int32{100: {1, 2, 3}}, p1.ML)
				assert.DeepEqual(t, map[int32][]int32{101: {4, 5, 6}}, p1.MS)
			},
		},
		{
			name: "case_list",
			update: func(p0 *TestTypes) {
				p0.L0 = []int32{1, 2}
				p0.L1 = []string{"hello", "world"}
				p0.L2 = []*Msg{nil, {Type: vInt32}}
			},
			test: func(t *testing.T, p1 *TestTypes) {
				assert.DeepEqual(t, []int32{1, 2}, p1.L0)
				assert.DeepEqual(t, []string{"hello", "world"}, p1.L1)
				assert.DeepEqual(t, []*Msg{{}, {Type: vInt32}}, p1.L2)
			},
		},
		{
			name: "case_zero_len_list",
			update: func(p0 *TestTypes) {
				p0.L0 = []int32{}
				p0.L1 = []string{}
				p0.L2 = []*Msg{}
			},
			test: func(t *testing.T, p1 *TestTypes) {
				assert.DeepEqual(t, []int32{}, p1.L0)
				assert.DeepEqual(t, []string{}, p1.L1)
				assert.DeepEqual(t, []*Msg{}, p1.L2)
			},
		},
		{
			name: "case_set",
			update: func(p0 *TestTypes) {
				p0.S0 = []int32{1, 2}
				p0.S1 = []string{"hello", "world"}
			},
			test: func(t *testing.T, p1 *TestTypes) {
				assert.DeepEqual(t, []int32{1, 2}, p1.S0)
				assert.DeepEqual(t, []string{"hello", "world"}, p1.S1)
			},
		},
	}
	for _, tc := range testcases {
		name := tc.name
		updatef := tc.update
		testf := tc.test
		t.Run(name, func(t *testing.T) {
			p0 := NewTestTypes()
			updatef(p0) // update by testcase func

			n := EncodedSize(p0)
			b, err := Append(nil, p0)
			assert.Nil(t, err)
			assert.Equal(t, n, len(b))

			// verify by gopkg thrift
			n, err = thrift.Binary.Skip(b, thrift.TType(tSTRUCT))
			assert.Nil(t, err)
			assert.Equal(t, n, len(b))

			p1 := &TestTypes{}
			n, err = Decode(b, p1)
			assert.Nil(t, err)
			assert.Equal(t, len(b), n)

			testf(t, p1) // test by testcase func
		})
	}
}

func TestDecodeOptional(t *testing.T) {
	type testcase struct {
		name   string
		update func(p *TestTypesOptional)
		test   func(t *testing.T, p1 *TestTypesOptional)
	}

	var (
		vInt16   = int16(rand.Uint32() & 0xffff)
		vInt32   = int32(rand.Uint32())
		vInt64   = int64(rand.Uint64())
		vFloat64 = math.Float64frombits(rand.Uint64())
		vTrue    = true
		vString  = "hello"
		vByte    = int8(0x55)
		vEnum    = Numberz(int32(rand.Uint32()))
	)

	for math.IsNaN(vFloat64) { // fix test failure
		vFloat64 = math.Float64frombits(rand.Uint64())
	}

	testcases := []testcase{
		{
			name:   "case_bool",
			update: func(p0 *TestTypesOptional) { p0.FBool = &vTrue },
			test:   func(t *testing.T, p1 *TestTypesOptional) { assert.Equal(t, vTrue, *p1.FBool) },
		},
		{
			name:   "case_string",
			update: func(p0 *TestTypesOptional) { p0.String_ = &vString },
			test:   func(t *testing.T, p1 *TestTypesOptional) { assert.Equal(t, vString, *p1.String_) },
		},
		{
			name:   "case_byte",
			update: func(p0 *TestTypesOptional) { p0.FByte = &vByte },
			test:   func(t *testing.T, p1 *TestTypesOptional) { assert.Equal(t, vByte, *p1.FByte) },
		},
		{
			name:   "case_int8",
			update: func(p0 *TestTypesOptional) { p0.I8 = &vByte },
			test:   func(t *testing.T, p1 *TestTypesOptional) { assert.Equal(t, vByte, *p1.I8) },
		},
		{
			name:   "case_int16",
			update: func(p0 *TestTypesOptional) { p0.I16 = &vInt16 },
			test:   func(t *testing.T, p1 *TestTypesOptional) { assert.Equal(t, vInt16, *p1.I16) },
		},
		{
			name:   "case_int32",
			update: func(p0 *TestTypesOptional) { p0.I32 = &vInt32 },
			test:   func(t *testing.T, p1 *TestTypesOptional) { assert.Equal(t, vInt32, *p1.I32) },
		},
		{
			name:   "case_int64",
			update: func(p0 *TestTypesOptional) { p0.I64 = &vInt64 },
			test:   func(t *testing.T, p1 *TestTypesOptional) { assert.Equal(t, vInt64, *p1.I64) },
		},
		{
			name:   "case_float64",
			update: func(p0 *TestTypesOptional) { p0.Double = &vFloat64 },
			test:   func(t *testing.T, p1 *TestTypesOptional) { assert.Equal(t, vFloat64, *p1.Double) },
		},
		{
			name:   "case_enum",
			update: func(p0 *TestTypesOptional) { p0.Enum = &vEnum },
			test:   func(t *testing.T, p1 *TestTypesOptional) { assert.Equal(t, vEnum, *p1.Enum) },
		},
		{
			name:   "case_typedef",
			update: func(p0 *TestTypesOptional) { p0.UID = &vInt64 },
			test:   func(t *testing.T, p1 *TestTypesOptional) { assert.Equal(t, vInt64, *p1.UID) },
		},
	}
	for _, tc := range testcases {
		name := tc.name
		updatef := tc.update
		testf := tc.test
		t.Run(name, func(t *testing.T) {
			p0 := NewTestTypesOptional()
			updatef(p0) // update by testcase func

			n := EncodedSize(p0)
			b, err := Append(nil, p0)
			assert.Nil(t, err)
			assert.Equal(t, n, len(b))

			// verify by gopkg thrift
			n, err = thrift.Binary.Skip(b, thrift.TType(tSTRUCT))
			assert.Nil(t, err)
			assert.Equal(t, n, len(b))

			p1 := &TestTypesOptional{}
			n, err = Decode(b, p1)
			assert.Nil(t, err)
			assert.Equal(t, len(b), n)

			testf(t, p1) // test by testcase func
		})
	}
}

func TestDecodeRequired(t *testing.T) {
	type S0 struct {
		V *bool `frugal:"1,optional,bool"`
	}
	type S1 struct {
		V bool `frugal:"1,required,bool"`
	}
	v := true
	p0 := &S0{}
	b, err := Append(nil, p0)
	assert.Nil(t, err)
	p1 := &S1{}
	_, err = Decode(b, p1)
	assert.DeepEqual(t, newRequiredFieldNotSetException("V"), err)

	p0.V = &v
	b, err = Append(nil, p0)
	assert.Nil(t, err)

	n, err := Decode(b, p1)
	assert.Nil(t, err)
	assert.Equal(t, len(b), n)
	assert.Equal(t, true, p1.V)
}

func TestDecodeUnknownFields(t *testing.T) {
	type Msg0 struct {
		I0 int32  `thrift:"i0,2" frugal:"2,default,i32"`
		S0 string `thrift:"s0,3" frugal:"3,default,string"`
	}

	type Msg1 struct { // without S0
		I0 int32 `thrift:"i0,2" frugal:"2,default,i32"`

		_unknownFields []byte
	}

	msg := Msg0{I0: 1, S0: "s0"}
	b := make([]byte, EncodedSize(msg))
	_, _ = Append(b[:0], msg)

	p := &Msg1{}
	_, _ = Decode(b, p)

	assert.Equal(t, msg.I0, p.I0)

	sz := fieldHeaderLen + strHeaderLen + len(msg.S0)
	testb := make([]byte, sz)
	testb = appendStringField(testb[:0], 3, msg.S0)
	assert.Equal(t, sz, len(testb))
	assert.BytesEqual(t, testb, p._unknownFields)
}

func TestDecodeOnlyUnknownFields(t *testing.T) {
	type Msg0 struct {
		I0 int32  `thrift:"i0,2" frugal:"2,default,i32"`
		S0 string `thrift:"s0,3" frugal:"3,default,string"`
	}

	roundTrip := func(t *testing.T, p any) {
		msg := Msg0{I0: 42, S0: "hello"}
		b, err := Append(nil, msg)
		assert.Nil(t, err)

		n, err := Decode(b, p)
		assert.Nil(t, err)
		assert.Equal(t, len(b), n)

		b2, err := Append(nil, p)
		assert.Nil(t, err)

		msg2 := &Msg0{}
		_, err = Decode(b2, msg2)
		assert.Nil(t, err)
		assert.Equal(t, msg.I0, msg2.I0)
		assert.Equal(t, msg.S0, msg2.S0)
	}

	a := &struct {
		_unknownFields []byte
	}{}
	roundTrip(t, a)
	assert.True(t, len(a._unknownFields) > 0)

	type UnknownFieldsType []byte
	b := &struct {
		_unknownFields UnknownFieldsType
	}{}
	roundTrip(t, b)
	assert.True(t, len(b._unknownFields) > 0)
}

func TestDecodeNoCopy(t *testing.T) {
	type Msg struct {
		A string `frugal:"1,default,string,nocopy"`
		B string `frugal:"2,default,string"`
		C []byte `frugal:"3,default,binary,nocopy"`
	}

	strA := "strA"
	strB := "strB"
	strC := "strC"
	sz := 3*(fieldHeaderLen+strHeaderLen) + len(strA) + len(strB) + len(strC)
	b := make([]byte, 0, sz)
	b = appendStringField(b, 1, strA)
	b = appendStringField(b, 2, strB)
	b = appendStringField(b, 3, strC)
	b = append(b, 0) // tSTOP

	p := &Msg{}
	_, err := Decode(b, p)
	assert.Nil(t, err)

	assert.Equal(t, strA, p.A)
	assert.Equal(t, strB, p.B)
	assert.Equal(t, strC, string(p.C))

	// check that nocopy fields point into b without mutating string bytes
	assert.True(t, unsafe.StringData(p.A) == &b[bytes.Index(b, []byte(strA))])
	assert.True(t, unsafe.StringData(p.B) != &b[bytes.Index(b, []byte(strB))])
	assert.True(t, unsafe.SliceData(p.C) == &b[bytes.Index(b, []byte(strC))])
	for _, s := range []string{strB, strC} {
		i := bytes.Index(b, []byte(s))
		b[i] = 'x'
	}
	assert.Equal(t, "strA", p.A)
	assert.Equal(t, "strB", p.B) // p.B has no `nocopy` option
	assert.Equal(t, "xtrC", string(p.C))

	type Msg2 struct {
		A int32 `frugal:"4,default,i32,nocopy"`
	}
	p2 := &Msg2{}
	_, err = Decode(b, p2)
	assert.True(t, err != nil)
	_ = p2
}

func TestDecodeStringShortBuffer(t *testing.T) {
	decoder := &tDecoder{}
	typ := &tType{T: tSTRING, Tag: defs.T_string}
	var result string
	ptr := unsafe.Pointer(&result)

	// A truncated header does not contain a length to check.
	for _, data := range [][]byte{nil, {0x00}, {0x00, 0x00, 0x00}} {
		n, err := decoder.decodeType(typ, data, ptr, 1)
		assert.True(t, err == io.ErrShortBuffer)
		assert.True(t, n <= len(data))

		n, err = decodeStringNoCopy(typ, data, ptr)
		assert.True(t, err == io.ErrShortBuffer)
		assert.True(t, n <= len(data))
	}

	// Normal case: decodeType
	data := []byte{0x00, 0x00, 0x00, 0x05, 'h', 'e', 'l', 'l', 'o'}
	result = ""
	n, err := decoder.decodeType(typ, data, ptr, 1)
	assert.Nil(t, err)
	assert.Equal(t, len(data), n)
	assert.Equal(t, "hello", result)

	// Normal case: decodeStringNoCopy
	n, err = decodeStringNoCopy(typ, data, ptr)
	assert.Nil(t, err)
	assert.Equal(t, len(data), n)
	assert.Equal(t, "hello", result)
}

// assertSizeLimit checks for a Thrift SIZE_LIMIT protocol exception.
func assertSizeLimit(t *testing.T, err error) {
	t.Helper()
	var pe *thrift.ProtocolException
	if !errors.As(err, &pe) {
		t.Fatalf("expected *thrift.ProtocolException, got %v", err)
	}
	assert.Equal(t, int32(thrift.SIZE_LIMIT), pe.TypeID())
}

func TestDecodeSizeExceedsBuffer(t *testing.T) {
	type Msg struct {
		S string          `frugal:"1,default,string"`
		B []byte          `frugal:"2,default,binary,nocopy"`
		L []int64         `frugal:"3,default,list<i64>"`
		M map[int16]int64 `frugal:"4,default,map<i16:i64>"`
		T []string        `frugal:"5,default,set<string>"`
	}
	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{"string", []byte{byte(tSTRING), 0, 1, 0, 0, 0, 5, 'h', 'e', 'l', 'l'}, "5 bytes, 4 remaining"},
		{"binary_nocopy", []byte{byte(tSTRING), 0, 2, 0, 0, 0, 5, 'h', 'e', 'l', 'l'}, "5 bytes, 4 remaining"},
		{"list", []byte{byte(tLIST), 0, 3, byte(tI64), 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 1}, "16 bytes, 8 remaining"},
		{"set", []byte{byte(tSET), 0, 5, byte(tSTRING), 0, 0, 0, 2, 0, 0, 0, 0}, "8 bytes, 4 remaining"},
		{"large_list", []byte{byte(tLIST), 0, 3, byte(tI64), 0x7f, 0xff, 0xff, 0xff}, "17179869176 bytes, 0 remaining"},
		{"large_map", []byte{byte(tMAP), 0, 4, byte(tI16), byte(tI64), 0x7f, 0xff, 0xff, 0xff}, "21474836470 bytes, 0 remaining"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Check both decoding a known field and skipping an unknown field.
			for _, dst := range []any{&Msg{}, &struct{}{}} {
				_, err := Decode(tc.data, dst)
				assertSizeLimit(t, err)
				assert.True(t, strings.Contains(err.Error(), tc.want), err)
			}
		})
	}
}
