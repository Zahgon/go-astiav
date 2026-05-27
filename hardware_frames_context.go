package astiav

//#include <libavcodec/avcodec.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVHWFramesContext.html
type HardwareFramesContext struct {
	c *C.struct_AVBufferRef
}

func newHardwareFramesContextFromC(c *C.struct_AVBufferRef) *HardwareFramesContext {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/hwcontext_8c.html#ac45a7c039eb4e084b692f69ff5f2e217
func AllocHardwareFramesContext(hdc *HardwareDeviceContext) *HardwareFramesContext {
	_ = "STUB: not implemented"
	return nil
}

func (hfc *HardwareFramesContext) Free() { _ = "STUB: not implemented"; return }

func (hfc *HardwareFramesContext) data() *C.AVHWFramesContext {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/structAVHWFramesContext.html#a9e6f29d0f744930cdd0e8bdff8771520
func (hfc *HardwareFramesContext) SetWidth(width int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVHWFramesContext.html#ae61bbe1d8645a0c573085e29f1d0a58f
func (hfc *HardwareFramesContext) SetHeight(height int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVHWFramesContext.html#a045bc1713932804f6ceef170a5578e0e
func (hfc *HardwareFramesContext) SetHardwarePixelFormat(format PixelFormat) {
	_ = "STUB: not implemented"
	return
}

// https://ffmpeg.org/doxygen/8.0/structAVHWFramesContext.html#a663a9aceca97aa7b2426c9aba6543e4a
func (hfc *HardwareFramesContext) SetSoftwarePixelFormat(swFormat PixelFormat) {
	_ = "STUB: not implemented"
	return
}

// https://ffmpeg.org/doxygen/8.0/structAVHWFramesContext.html#a9c3a94dcd9c96e19059b56a6bae9c764
func (hfc *HardwareFramesContext) SetInitialPoolSize(initialPoolSize int) {
	_ = "STUB: not implemented"
	return
}

// https://ffmpeg.org/doxygen/8.0/hwcontext_8c.html#a66a7e1ebc7e459ce07d3de6639ac7e38
func (hfc *HardwareFramesContext) Initialize() error { _ = "STUB: not implemented"; return nil }
