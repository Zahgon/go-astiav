package astiav

//#include <libavcodec/avcodec.h>
//#include <stdlib.h>
//#include <stdint.h>
import "C"

func stringFromC(len int, fn func(buf *C.char, size C.size_t) error) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func bytesFromC(fn func(size *C.size_t) *C.uint8_t) []byte { _ = "STUB: not implemented"; return nil }

func bytesToC(b []byte, fn func(b *C.uint8_t, size C.size_t) error) error {
	_ = "STUB: not implemented"
	return nil
}

// TODO Rename?
func setBytesWithIntSizeInC(b []byte, d **C.uint8_t, size *C.int) error {
	_ = "STUB: not implemented"
	return nil
}
