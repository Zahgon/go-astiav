package astiav

//#include <libavfilter/avfilter.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVFilterInOut.html
type FilterInOut struct {
	c *C.AVFilterInOut
}

func newFilterInOutFromC(c *C.AVFilterInOut) *FilterInOut { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/group__lavfi.html#ga6e1c2931e15eb4283c59c6ccc8b83919
func AllocFilterInOut() *FilterInOut { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/group__lavfi.html#ga294500a9856260eb1552354fd9d9a6c4
func (i *FilterInOut) Free() { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVFilterInOut.html#a88afecac258f51aab7e9a9db9e7a4d58
func (i *FilterInOut) SetName(n string) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVFilterInOut.html#a3227857d0b955b639f4950d13e4e6f40
func (i *FilterInOut) SetFilterContext(c *FilterContext) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVFilterInOut.html#a386ff90d40aa22f5612dd5eca734ed48
func (i *FilterInOut) SetPadIdx(idx int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVFilterInOut.html#af8c8cf9ffb650974d19e791f5bb7cf33
func (i *FilterInOut) SetNext(n *FilterInOut) { _ = "STUB: not implemented"; return }
