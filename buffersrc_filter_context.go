package astiav

//#include <libavfilter/buffersrc.h>
import "C"

type BuffersrcFilterContext struct {
	fc *FilterContext
}

func newBuffersrcFilterContext(fc *FilterContext) *BuffersrcFilterContext {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/group__lavfi__buffersrc.html#ga73ed90c3c3407f36e54d65f91faaaed9
func (bfc *BuffersrcFilterContext) AddFrame(f *Frame, fs BuffersrcFlags) error {
	_ = "STUB: not implemented"
	return nil
}

func (bfc *BuffersrcFilterContext) FilterContext() *FilterContext {
	_ = "STUB: not implemented"

	// https://ffmpeg.org/doxygen/8.0/group__lavfi.html#ga8c15af28902395399fe455f6f8236848
	return nil
}

func (bfc *BuffersrcFilterContext) Initialize(d *Dictionary) error {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/group__lavfi__buffersrc.html#ga398cd2a84f8b4a588197ab9d90135048
func (bfc *BuffersrcFilterContext) SetParameters(bfcp *BuffersrcFilterContextParameters) error {
	_ = "STUB: not implemented"
	return nil
}
