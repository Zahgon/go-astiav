package astiav

import "unsafe"

type PrivateData struct {
	c unsafe.Pointer
}

func newPrivateDataFromC(c unsafe.Pointer) *PrivateData { _ = "STUB: not implemented"; return nil }

func (pd *PrivateData) Options() *Options { _ = "STUB: not implemented"; return nil }
