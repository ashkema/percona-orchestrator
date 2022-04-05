// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

<<<<<<<< HEAD:vendor/golang.org/x/crypto/ssh/terminal/term_unix_other.go
//go:build aix || linux || solaris || zos

package term
========
// +build !linux,arm64
>>>>>>>> adc6f716 (RBAC works on STG):vendor/golang.org/x/sys/cpu/cpu_other_arm64.go

package cpu

const cacheLineSize = 64

func doinit() {}
