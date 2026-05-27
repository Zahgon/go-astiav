package astiav

//#include <libavcodec/avcodec.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVCodecHWConfig.html
type CodecHardwareConfig struct {
	c *C.AVCodecHWConfig
}

func newCodecHardwareConfigFromC(c *C.AVCodecHWConfig) CodecHardwareConfig {
	_ = "STUB: not implemented"
	return *new(CodecHardwareConfig)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecHWConfig.html#a1474cb73c1f41e377dc5070ae373ac40
func (chc CodecHardwareConfig) HardwareDeviceType() HardwareDeviceType {
	_ = "STUB: not implemented"
	return *new(HardwareDeviceType)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecHWConfig.html#a208c924c3f626b01bf2020eef9eb4905
func (chc CodecHardwareConfig) MethodFlags() CodecHardwareConfigMethodFlags {
	_ = "STUB: not implemented"
	return *new(CodecHardwareConfigMethodFlags)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecHWConfig.html#a9352b11d6d6b315fe3c61b65447d5174
func (chc CodecHardwareConfig) PixelFormat() PixelFormat {
	_ = "STUB: not implemented"
	return *new(PixelFormat)
}
