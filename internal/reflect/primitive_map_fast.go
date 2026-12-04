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
	"encoding/binary"
	"io"
	"reflect"
	"unsafe"
)

var (
	// Exact types keep named maps, named keys, and enum-valued maps on the
	// generic path, where their Go representations are handled correctly.
	stringInt64MapType  = reflect.TypeOf(map[string]int64(nil))
	stringStringMapType = reflect.TypeOf(map[string]string(nil))
)

// setPrimitiveMapFastPath avoids reflective size calculation for the most
// common string-keyed primitive maps. Encoding already uses registered direct
// map fast paths.
func setPrimitiveMapFastPath(t *tType) {
	switch {
	case t.RT == stringInt64MapType && t.K.T == tSTRING && t.V.T == tI64:
		t.EncodedSizeFunc = encodedStringInt64MapSize
	case t.RT == stringStringMapType && t.K.T == tSTRING && t.V.T == tSTRING:
		t.EncodedSizeFunc = encodedStringStringMapSize
	}
}

func encodedStringInt64MapSize(p unsafe.Pointer) (int, error) {
	m := *(*map[string]int64)(p)
	n := mapHeaderLen + len(m)*(strHeaderLen+8)
	for key := range m {
		n += len(key)
	}
	return n, nil
}

func encodedStringStringMapSize(p unsafe.Pointer) (int, error) {
	m := *(*map[string]string)(p)
	n := mapHeaderLen + len(m)*2*strHeaderLen
	for key, value := range m {
		n += len(key) + len(value)
	}
	return n, nil
}

func (d *tDecoder) decodePrimitiveMap(t *tType, b []byte, p unsafe.Pointer, size int) (int, error, bool) {
	switch {
	case t.RT == stringInt64MapType && t.K.T == tSTRING && t.V.T == tI64:
		n, err := d.decodeStringInt64Map(b, p, size)
		return n, err, true
	case t.RT == stringStringMapType && t.K.T == tSTRING && t.V.T == tSTRING:
		n, err := d.decodeStringStringMap(b, p, size)
		return n, err, true
	default:
		return 0, nil, false
	}
}

func (d *tDecoder) decodeMapString(b []byte, offset int) (string, int, error) {
	if len(b)-offset < strHeaderLen {
		return "", offset, io.ErrShortBuffer
	}
	size := int(int32(binary.BigEndian.Uint32(b[offset:])))
	if size < 0 {
		return "", offset, errNegativeSize
	}
	offset += strHeaderLen
	if size > len(b)-offset {
		return "", offset, newSizeExceedsBufferException(size, len(b)-offset)
	}
	data := b[offset : offset+size]
	if d.borrowInput {
		data = d.borrowedInput(b)[offset : offset+size]
		if len(data) == 0 {
			return "", offset, nil
		}
		return unsafe.String(unsafe.SliceData(data), len(data)), offset + size, nil
	}
	return string(data), offset + size, nil
}

func (d *tDecoder) decodeStringInt64Map(b []byte, p unsafe.Pointer, size int) (int, error) {
	offset := mapHeaderLen
	result := make(map[string]int64, size)
	for i := 0; i < size; i++ {
		key, next, err := d.decodeMapString(b, offset)
		if err != nil {
			return next, err
		}
		offset = next
		if len(b)-offset < 8 {
			return offset, io.ErrShortBuffer
		}
		result[key] = int64(binary.BigEndian.Uint64(b[offset:]))
		offset += 8
	}
	*(*map[string]int64)(p) = result
	return offset, nil
}

func (d *tDecoder) decodeStringStringMap(b []byte, p unsafe.Pointer, size int) (int, error) {
	offset := mapHeaderLen
	result := make(map[string]string, size)
	for i := 0; i < size; i++ {
		key, next, err := d.decodeMapString(b, offset)
		if err != nil {
			return next, err
		}
		value, next, err := d.decodeMapString(b, next)
		if err != nil {
			return next, err
		}
		result[key] = value
		offset = next
	}
	*(*map[string]string)(p) = result
	return offset, nil
}
