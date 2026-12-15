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

func TestEmbeddedUnknownFields(t *testing.T) {
	type fields struct {
		_unknownFields []byte
	}
	type first struct {
		fields
		A int32 `frugal:"1,default,i32"`
	}
	type second struct {
		Pad []byte
		fields
	}
	type nested struct {
		A int32 `frugal:"1,default,i32"`
		second
	}
	type ptrEmbed struct {
		Pad []byte
		*fields
	}

	t.Run("value", func(t *testing.T) {
		unknown := fields{_unknownFields: []byte{byte(tBYTE), 0, 3, 9}}
		checkEncodingRoundTrip(t, &first{fields: unknown, A: 1}, &first{})
		checkEncodingRoundTrip(t, &second{fields: unknown}, &second{})
		checkEncodingRoundTrip(t, &nested{A: 1, second: second{fields: unknown}}, &nested{})
	})

	t.Run("nil pointer", func(t *testing.T) {
		v := ptrEmbed{Pad: []byte{byte(tBYTE), 0, 2, 8}}
		before := v
		assert.Equal(t, 1, EncodedSize(&v))
		b, err := Append(nil, &v)
		assert.Nil(t, err)
		assert.BytesEqual(t, []byte{byte(tSTOP)}, b)

		b = []byte{byte(tBYTE), 0, 1, 7, byte(tSTOP)}
		n, err := Decode(b, &v)
		assert.Nil(t, err)
		assert.Equal(t, len(b), n)
		assert.DeepEqual(t, before, v)
		assert.True(t, v.fields == nil)
	})
}

func TestReplaceUnknownFieldsOnReuse(t *testing.T) {
	type fields struct {
		_unknownFields []byte
	}
	type embedded struct {
		N *int8 `frugal:"1,optional,i8"`
		fields
	}
	var direct fields
	var nested embedded
	for _, tc := range []struct {
		dst    any
		fields *fields
	}{{&direct, &direct}, {&nested, &nested.fields}} {
		unknown := []byte{byte(tBYTE), 0, 3, 9}
		_, err := Decode(append(unknown, byte(tSTOP)), tc.dst)
		assert.Nil(t, err)
		assert.BytesEqual(t, unknown, tc.fields._unknownFields)

		_, err = Decode(nil, tc.dst)
		assert.True(t, err != nil)
		assert.BytesEqual(t, unknown, tc.fields._unknownFields)

		_, err = Decode([]byte{byte(tSTOP)}, tc.dst)
		assert.Nil(t, err)
		assert.Nil(t, tc.fields._unknownFields)
		b, err := Append(nil, tc.dst)
		assert.Nil(t, err)
		assert.BytesEqual(t, []byte{byte(tSTOP)}, b)
	}
	// Omitted known fields retain their values across calls.
	_, err := Decode([]byte{byte(tBYTE), 0, 1, 7, byte(tSTOP)}, &nested)
	assert.Nil(t, err)
	_, err = Decode([]byte{byte(tSTOP)}, &nested)
	assert.Nil(t, err)
	assert.Equal(t, int8(7), *nested.N)
}
