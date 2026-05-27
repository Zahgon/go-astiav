package astiav

//#include <libavfilter/buffersrc.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html
type BuffersrcFilterContextParameters struct {
	c *C.AVBufferSrcParameters
}

func newBuffersrcFilterContextParametersFromC(c *C.AVBufferSrcParameters) *BuffersrcFilterContextParameters {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/group__lavfi__buffersrc.html#gaae82d4f8a69757ce01421dd3167861a5
func AllocBuffersrcFilterContextParameters() *BuffersrcFilterContextParameters {
	_ = "STUB: not implemented"
	return nil
}

func (bfcp *BuffersrcFilterContextParameters) Free() { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a5267368bf88b4f2a65a5e06ac3f9ecd4
func (bfcp *BuffersrcFilterContextParameters) ChannelLayout() ChannelLayout {
	_ = "STUB: not implemented"
	return *new(ChannelLayout)
}

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a5267368bf88b4f2a65a5e06ac3f9ecd4
func (bfcp *BuffersrcFilterContextParameters) SetChannelLayout(l ChannelLayout) {
	_ = "STUB: not implemented"
	return
	//nolint: errcheck
}

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a442add2b039f416dd7c92ccf1ccd0d3b
func (bfcp *BuffersrcFilterContextParameters) ColorRange() ColorRange {
	_ = "STUB: not implemented"
	return *new(ColorRange)
}

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a442add2b039f416dd7c92ccf1ccd0d3b
func (bfcp *BuffersrcFilterContextParameters) SetColorRange(r ColorRange) {
	_ = "STUB: not implemented"
	return
}

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a700226626af70f787c930d7506554757
func (bfcp *BuffersrcFilterContextParameters) ColorSpace() ColorSpace {
	_ = "STUB: not implemented"
	return *new(ColorSpace)
}

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a700226626af70f787c930d7506554757
func (bfcp *BuffersrcFilterContextParameters) SetColorSpace(s ColorSpace) {
	_ = "STUB: not implemented"
	return
}

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a032a202496206e18449c66233058647a
func (bfcp *BuffersrcFilterContextParameters) Framerate() Rational {
	_ = "STUB: not implemented"
	return *new(Rational)
}

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a032a202496206e18449c66233058647a
func (bfcp *BuffersrcFilterContextParameters) SetFramerate(f Rational) {
	_ = "STUB: not implemented"
	return

	// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a86c49b4202433037c9e2b0b6ae541534
}

func (bfcp *BuffersrcFilterContextParameters) SetHardwareFramesContext(hfc *HardwareFramesContext) {
	_ = "STUB: not implemented"
	return
}

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a89783d603b84908fb1998bbbea981b70
func (bfcp *BuffersrcFilterContextParameters) Height() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a89783d603b84908fb1998bbbea981b70
func (bfcp *BuffersrcFilterContextParameters) SetHeight(height int) {
	_ = "STUB: not implemented"
	return
}

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a56f28f81f1a86cecc39a8d61674912b8
func (bfcp *BuffersrcFilterContextParameters) PixelFormat() PixelFormat {
	_ = "STUB: not implemented"
	return *new(PixelFormat)
}

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a56f28f81f1a86cecc39a8d61674912b8
func (bfcp *BuffersrcFilterContextParameters) SetPixelFormat(f PixelFormat) {
	_ = "STUB: not implemented"
	return
}

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#ae47c141ea7a7770351613242229f951a
func (bfcp *BuffersrcFilterContextParameters) SampleAspectRatio() Rational {
	_ = "STUB: not implemented"
	return *new(Rational)
}

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#ae47c141ea7a7770351613242229f951a
func (bfcp *BuffersrcFilterContextParameters) SetSampleAspectRatio(r Rational) {
	_ = "STUB: not implemented"
	return
}

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a56f28f81f1a86cecc39a8d61674912b8
func (bfcp *BuffersrcFilterContextParameters) SampleFormat() SampleFormat {
	_ = "STUB: not implemented"
	return *new(SampleFormat)
}

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a56f28f81f1a86cecc39a8d61674912b8
func (bfcp *BuffersrcFilterContextParameters) SetSampleFormat(f SampleFormat) {
	_ = "STUB: not implemented"
	return
}

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a34a1613f1e80f8520c159fac59e29834
func (bfcp *BuffersrcFilterContextParameters) SampleRate() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a34a1613f1e80f8520c159fac59e29834
func (bfcp *BuffersrcFilterContextParameters) SetSampleRate(sampleRate int) {
	_ = "STUB: not implemented"
	return
}

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a7767325c1259942a33586f05c90e38b0
func (bfcp *BuffersrcFilterContextParameters) TimeBase() Rational {
	_ = "STUB: not implemented"
	return *new(Rational)
}

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a7767325c1259942a33586f05c90e38b0
func (bfcp *BuffersrcFilterContextParameters) SetTimeBase(r Rational) {
	_ = "STUB: not implemented"
	return

	// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a6c6f3d9ed8b427070e9055e7ac61263f
}

func (bfcp *BuffersrcFilterContextParameters) Width() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVBufferSrcParameters.html#a6c6f3d9ed8b427070e9055e7ac61263f
func (bfcp *BuffersrcFilterContextParameters) SetWidth(width int) {
	_ = "STUB: not implemented"
	return
}
