package astiav

//#include <libavcodec/bsf.h>
//#include <stdlib.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVBitStreamFilter.html
type BitStreamFilter struct {
	c *C.AVBitStreamFilter
}

func newBitStreamFilterFromC(c *C.AVBitStreamFilter) *BitStreamFilter {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/group__lavc__bsf.html#gae491493190b45698ebd43db28c4e8fe9
func FindBitStreamFilterByName(n string) *BitStreamFilter { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVBitStreamFilter.html#a33c3cb51bd13060da35481655b41e4e5
func (bsf *BitStreamFilter) Name() string { _ = "STUB: not implemented"; return "" }

func (bsf *BitStreamFilter) String() string { _ = "STUB: not implemented"; return "" }
