package astiav

//#include <libavfilter/avfilter.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVFilterContext.html
type FilterContext struct {
	c *C.AVFilterContext
}

func newFilterContext(c *C.AVFilterContext) *FilterContext { _ = "STUB: not implemented"; return nil }

var _ Classer = (*FilterContext)(nil)

// https://ffmpeg.org/doxygen/8.0/group__lavfi.html#ga0ea7664a3ce6bb677a830698d358a179
func (fc *FilterContext) Free() {
	_ = "STUB: not implemented"

	// Make sure to clone the classer before freeing the object since
	// the C free method may reset the pointer
	return
}

// Make sure to remove from classers after freeing the object since
// the C free method may use methods needing the classer

// https://ffmpeg.org/doxygen/8.0/structAVFilterContext.html#a00ac82b13bb720349c138310f98874ca
func (fc *FilterContext) Class() *Class { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVFilterContext.html#addd946fbe5af506a2b19f9ad7cb97c35
func (fc *FilterContext) SetHardwareDeviceContext(hdc *HardwareDeviceContext) {
	_ = "STUB: not implemented"
	return
}

// https://ffmpeg.org/doxygen/8.0/structAVFilterContext.html#a6eee53e57dddfa7cca1cade870c8a44e
func (fc *FilterContext) Filter() *Filter { _ = "STUB: not implemented"; return nil }
