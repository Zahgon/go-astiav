package astiav

//#include <libavcodec/avcodec.h>
//#include <libavutil/hwcontext.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVHWDeviceContext.html
type HardwareDeviceContext struct {
	c *C.AVBufferRef
}

// https://ffmpeg.org/doxygen/8.0/hwcontext_8c.html#a21fbd088225e4e25c4d9a01b3f5e8c51
func CreateHardwareDeviceContext(t HardwareDeviceType, device string, options *Dictionary, flags int) (*HardwareDeviceContext, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// https://ffmpeg.org/doxygen/8.0/hwcontext_8c.html#a80f4c1184e1758150b6d9bc0adf2c1df
func (hdc *HardwareDeviceContext) HardwareFramesConstraints() *HardwareFramesConstraints {
	_ = "STUB: not implemented"
	return nil
}

func (hdc *HardwareDeviceContext) Free() { _ = "STUB: not implemented"; return }
