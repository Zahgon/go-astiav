package astiav

//#include <libavfilter/buffersink.h>
import "C"

type BuffersinkFilterContext struct {
	fc *FilterContext
}

func newBuffersinkFilterContext(fc *FilterContext) *BuffersinkFilterContext {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/group__lavfi__buffersink__accessors.html#gaad918036937648701c09f9612f42706e
func (bfc *BuffersinkFilterContext) ChannelLayout() ChannelLayout {
	_ = "STUB: not implemented"
	return *new(ChannelLayout)
}

// https://ffmpeg.org/doxygen/8.0/group__lavfi__buffersink__accessors.html#gab80976e506ab88d23d94bb6d7a4051bd
func (bfc *BuffersinkFilterContext) ColorRange() ColorRange {
	_ = "STUB: not implemented"
	return *new(ColorRange)
}

// https://ffmpeg.org/doxygen/8.0/group__lavfi__buffersink__accessors.html#gaad817cdcf5493c385126e8e17c5717f2
func (bfc *BuffersinkFilterContext) ColorSpace() ColorSpace {
	_ = "STUB: not implemented"
	return *new(ColorSpace)
}

func (bfc *BuffersinkFilterContext) FilterContext() *FilterContext {
	_ = "STUB: not implemented"

	// https://ffmpeg.org/doxygen/8.0/group__lavfi__buffersink__accessors.html#ga55614fd28de2fa05b04f427390061d5b
	return nil
}

func (bfc *BuffersinkFilterContext) FrameRate() Rational {
	_ = "STUB: not implemented"
	return *new(Rational)
}

// https://ffmpeg.org/doxygen/8.0/group__lavfi__buffersink.html#ga71ae9c529c8da51681e12faa37d1a395
func (bfc *BuffersinkFilterContext) GetFrame(f *Frame, fs BuffersinkFlags) error {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/group__lavfi__buffersink__accessors.html#ga955ecf3680e71e10429d7500343be25c
func (bfc *BuffersinkFilterContext) Height() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/group__lavfi__buffersink__accessors.html#ga1eb8bbf583ffb7cc29aaa1944b1e699c
func (bfc *BuffersinkFilterContext) MediaType() MediaType {
	_ = "STUB: not implemented"
	return *new(MediaType)
}

// https://ffmpeg.org/doxygen/8.0/group__lavfi__buffersink__accessors.html#ga402ddbef6f7347869725696846ac81eb
func (bfc *BuffersinkFilterContext) PixelFormat() PixelFormat {
	_ = "STUB: not implemented"
	return *new(PixelFormat)
}

// https://ffmpeg.org/doxygen/8.0/group__lavfi__buffersink__accessors.html#gaa38ee33e1c7f6f7cb190bd2330e5f848
func (bfc *BuffersinkFilterContext) SampleAspectRatio() Rational {
	_ = "STUB: not implemented"
	return *new(Rational)
}

// https://ffmpeg.org/doxygen/8.0/group__lavfi__buffersink__accessors.html#ga402ddbef6f7347869725696846ac81eb
func (bfc *BuffersinkFilterContext) SampleFormat() SampleFormat {
	_ = "STUB: not implemented"
	return *new(SampleFormat)
}

// https://ffmpeg.org/doxygen/8.0/group__lavfi__buffersink__accessors.html#ga2af714e82f48759551acdbc4488ded4a
func (bfc *BuffersinkFilterContext) SampleRate() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/group__lavfi__buffersink__accessors.html#gabc82f65ec7f4fa47c5216260639258a1
func (bfc *BuffersinkFilterContext) TimeBase() Rational {
	_ = "STUB: not implemented"
	return *new(Rational)
}

// https://ffmpeg.org/doxygen/8.0/group__lavfi__buffersink__accessors.html#gac8c86515d2ef56090395dfd74854c835
func (bfc *BuffersinkFilterContext) Width() int { _ = "STUB: not implemented"; return 0 }
