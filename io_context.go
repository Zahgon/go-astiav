package astiav

//#include <libavformat/avformat.h>
//#include "io_context.h"
import "C"
import (
	"sync"
	"unsafe"
)

// https://ffmpeg.org/doxygen/8.0/structAVIOContext.html
type IOContext struct {
	c         *C.AVIOContext
	handlerID unsafe.Pointer
}

func newIOContextFromC(c *C.AVIOContext) *IOContext { _ = "STUB: not implemented"; return nil }

var _ Classer = (*IOContext)(nil)

type IOContextReadFunc func(b []byte) (n int, err error)

type IOContextSeekFunc func(offset int64, whence int) (n int64, err error)

type IOContextWriteFunc func(b []byte) (n int, err error)

// https://ffmpeg.org/doxygen/8.0/avio_8h.html#a50c588d3c44707784f3afde39e1c181c
func AllocIOContext(bufferSize int, writable bool, readFunc IOContextReadFunc, seekFunc IOContextSeekFunc, writeFunc IOContextWriteFunc) (ic *IOContext, err error) {
	_ = "STUB: not implemented"
	// Invalid buffer size
	return nil, nil
}

// Allocate buffer

// Make sure buffer is freed in case of error

// Since go doesn't allow c to store pointers to go data, we need to create this C pointer

// Make sure handler id is freed in case of error

// Get callbacks

// Get write flag

// Allocate io context

// Create io context

// Store handler

// https://ffmpeg.org/doxygen/8.0/avio_8c.html#ae8589aae955d16ca228b6b9d66ced33d
func OpenIOContext(filename string, flags IOContextFlags, ii *IOInterrupter, d *Dictionary) (*IOContext, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ic *IOContext) Class() *Class { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/avio_8c.html#ae118a1f37f1e48617609ead9910aac15
func (ic *IOContext) Close() error {
	_ = "STUB: not implemented"

	// Make sure to clone the classer before freeing the object since
	// the C free method may reset the pointer
	return nil
}

// Error is returned when closing the url but pointer has been freed at this point
// therefore we must make sure classers are cleaned up properly even on error

// Make sure to remove from classers after freeing the object since
// the C free method may use methods needing the classer

// https://ffmpeg.org/doxygen/8.0/avio_8h.html#ad1baf8cd6711f05a45d0339cafe2d21d
func (ic *IOContext) Free() { _ = "STUB: not implemented"; return }

// Make sure to clone the classer before freeing the object since
// the C free method may reset the pointer

// Make sure to remove from classers after freeing the object since
// the C free method may use methods needing the classer

// https://ffmpeg.org/doxygen/8.0/avio_8h.html#a53843d2cbe6282d994fcf59c03d59294
func (ic *IOContext) Read(b []byte) (n int, err error) {
	_ = "STUB: not implemented"
	// Nothing to read
	return 0, nil
}

// Allocate buffer

// Make sure buffer is freed

// Read

// Copy

// https://ffmpeg.org/doxygen/8.0/avio_8h.html#a03e23bf0144030961c34e803c71f614f
func (ic *IOContext) Seek(offset int64, whence int) (int64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// https://ffmpeg.org/doxygen/8.0/avio_8h.html#acc3626afc6aa3964b75d02811457164e
func (ic *IOContext) Write(b []byte) {
	_ = "STUB: not implemented"
	// Nothing to write
	return
}

// Write

// https://ffmpeg.org/doxygen/8.0/avio_8h.html#ad88b866a118c17c95663f7782b2e8946
func (ic *IOContext) Flush() { _ = "STUB: not implemented"; return }

type ioContextHandler struct {
	r IOContextReadFunc
	s IOContextSeekFunc
	w IOContextWriteFunc
}

var ioContextHandlers = newIOContextHandlerPool()

type ioContextHandlerPool struct {
	m sync.Mutex
	p map[unsafe.Pointer]*ioContextHandler
}

func newIOContextHandlerPool() *ioContextHandlerPool { _ = "STUB: not implemented"; return nil }

func (p *ioContextHandlerPool) set(id unsafe.Pointer, h *ioContextHandler) {
	_ = "STUB: not implemented"
	return
}

func (p *ioContextHandlerPool) get(id unsafe.Pointer) (h *ioContextHandler, ok bool) {
	_ = "STUB: not implemented"
	return nil, false
}

func (p *ioContextHandlerPool) del(id unsafe.Pointer) { _ = "STUB: not implemented"; return }

//export goAstiavIOContextReadFunc
func goAstiavIOContextReadFunc(opaque unsafe.Pointer, buf *C.uint8_t, bufSize C.int) C.int {
	_ = "STUB: not implemented"
	// Get handler
	return *new(C.int)
}

// Create go buffer

// Read

// Copy

//export goAstiavIOContextSeekFunc
func goAstiavIOContextSeekFunc(opaque unsafe.Pointer, offset C.int64_t, whence C.int) C.int64_t {
	_ = "STUB: not implemented"
	// Get handler
	return *new(C.int64_t)
}

// Seek

//export goAstiavIOContextWriteFunc
func goAstiavIOContextWriteFunc(opaque unsafe.Pointer, buf *C.uint8_t, bufSize C.int) C.int {
	_ = "STUB: not implemented"
	// Get handler
	return *new(C.int)
}

// Write
