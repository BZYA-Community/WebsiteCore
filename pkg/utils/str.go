// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package utils

import (
	"unsafe"
)

func String(data []byte) string {
	if size := len(data); size > 0 {
		return unsafe.String(unsafe.SliceData(data), size)
	}
	return ""
}
