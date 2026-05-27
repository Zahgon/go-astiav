package astiav

//#include "class.h"
import "C"
import (
	"sync"
	"unsafe"
)

// https://ffmpeg.org/doxygen/8.0/structAVClass.html
type Class struct {
	c   *C.AVClass
	ptr unsafe.Pointer
}

func newClassFromC(ptr unsafe.Pointer) *Class { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVClass.html#a5fc161d93a0d65a608819da20b7203ba
func (c *Class) Category() ClassCategory { _ = "STUB: not implemented"; return *new(ClassCategory) }

// https://ffmpeg.org/doxygen/8.0/structAVClass.html#ad763b2e6a0846234a165e74574a550bd
func (c *Class) ItemName() string { _ = "STUB: not implemented"; return "" }

// https://ffmpeg.org/doxygen/8.0/structAVClass.html#aa8883e113a3f2965abd008f7667db7eb
func (c *Class) Name() string { _ = "STUB: not implemented"; return "" }

// https://ffmpeg.org/doxygen/8.0/structAVClass.html#a88948c8a7c6515181771615a54a808bf
func (c *Class) Parent() *Class { _ = "STUB: not implemented"; return nil }

func (c *Class) String() string { _ = "STUB: not implemented"; return "" }

type Classer interface {
	Class() *Class
}

var _ Classer = (*UnknownClasser)(nil)

type UnknownClasser struct {
	c *Class
}

func newUnknownClasser(ptr unsafe.Pointer) *UnknownClasser { _ = "STUB: not implemented"; return nil }

func (c *UnknownClasser) Class() *Class { _ = "STUB: not implemented"; return nil }

var _ Classer = (*ClonedClasser)(nil)

type ClonedClasser struct {
	c *Class
}

func newClonedClasser(c Classer) *ClonedClasser { _ = "STUB: not implemented"; return nil }

func (c *ClonedClasser) Class() *Class { _ = "STUB: not implemented"; return nil }

var classers = newClasserPool()

type classerPool struct {
	m sync.Mutex
	p map[unsafe.Pointer]Classer
}

func newClasserPool() *classerPool { _ = "STUB: not implemented"; return nil }

func (p *classerPool) unsafePointer(c Classer) unsafe.Pointer {
	_ = "STUB: not implemented"
	return *new(unsafe.Pointer)
}

func (p *classerPool) set(c Classer) { _ = "STUB: not implemented"; return }

func (p *classerPool) del(c Classer) { _ = "STUB: not implemented"; return }

func (p *classerPool) get(ptr unsafe.Pointer) (Classer, bool) {
	_ = "STUB: not implemented"
	return *new(Classer), false
}
