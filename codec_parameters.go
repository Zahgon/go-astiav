package astiav

//#include <libavcodec/avcodec.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html
type CodecParameters struct {
	c *C.AVCodecParameters
}

// https://ffmpeg.org/doxygen/8.0/group__lavc__core.html#ga647755ab2252e93221bb345f3d5e414f
func AllocCodecParameters() *CodecParameters { _ = "STUB: not implemented"; return nil }

func newCodecParametersFromC(c *C.AVCodecParameters) *CodecParameters {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/group__lavc__core.html#ga950c8da55b8112077e640b6a0cb8cf36
func (cp *CodecParameters) Free() { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a5268fcf4ae8ed27edef54f836b926d93
func (cp *CodecParameters) BitRate() int64 { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a4d581c205b18108a4f00e8fb3a2b26f9
func (cp *CodecParameters) ChannelLayout() ChannelLayout {
	_ = "STUB: not implemented"
	return *new(ChannelLayout)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a4d581c205b18108a4f00e8fb3a2b26f9
func (cp *CodecParameters) SetChannelLayout(l ChannelLayout) { _ = "STUB: not implemented"; return }

//nolint: errcheck

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a9f76f2475ef24ff4c9771dd53072d040
func (cp *CodecParameters) CodecID() CodecID { _ = "STUB: not implemented"; return *new(CodecID) }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a9f76f2475ef24ff4c9771dd53072d040
func (cp *CodecParameters) SetCodecID(i CodecID) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a9b6f7d220d100ba73defab295623356b
func (cp *CodecParameters) CodecTag() CodecTag { _ = "STUB: not implemented"; return *new(CodecTag) }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a9b6f7d220d100ba73defab295623356b
func (cp *CodecParameters) SetCodecTag(t CodecTag) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#ae4c7ac718a75adb31b5f2076a02fdedf
func (cp *CodecParameters) ChromaLocation() ChromaLocation {
	_ = "STUB: not implemented"
	return *new(ChromaLocation)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#aa884cae3fd16b30c61201a686664f96b
func (cp *CodecParameters) ColorPrimaries() ColorPrimaries {
	_ = "STUB: not implemented"
	return *new(ColorPrimaries)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#afa6744d9b8766db47a5ff7bddf0f2404
func (cp *CodecParameters) ColorRange() ColorRange {
	_ = "STUB: not implemented"
	return *new(ColorRange)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#afa6744d9b8766db47a5ff7bddf0f2404
func (cp *CodecParameters) SetColorRange(r ColorRange) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a020398a4963e932853cefc169d90456d
func (cp *CodecParameters) ColorSpace() ColorSpace {
	_ = "STUB: not implemented"
	return *new(ColorSpace)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a020398a4963e932853cefc169d90456d
func (cp *CodecParameters) SetColorSpace(s ColorSpace) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#ac25ed8394e1efdbbcf28932ff0020893
func (cp *CodecParameters) ColorTransferCharacteristic() ColorTransferCharacteristic {
	_ = "STUB: not implemented"
	return *new(ColorTransferCharacteristic)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a9befe0b86412646017afb0051d144d13
func (cp *CodecParameters) ExtraData() []byte { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a9befe0b86412646017afb0051d144d13
func (cp *CodecParameters) SetExtraData(b []byte) error { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a0ce9631123719789e4c7b0c23c66d534
func (cp *CodecParameters) FrameSize() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a0ce9631123719789e4c7b0c23c66d534
func (cp *CodecParameters) SetFrameSize(i int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a1ec57ee84f19cf65d00eaa4d2a2253ce
func (cp *CodecParameters) Height() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a1ec57ee84f19cf65d00eaa4d2a2253ce
func (cp *CodecParameters) SetHeight(h int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a26ae48eeaf8b315eca03b207e11edc7c
func (cp *CodecParameters) Level() Level {
	_ = "STUB: not implemented"
	return *

	// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a26ae48eeaf8b315eca03b207e11edc7c
	new(Level)
}

func (cp *CodecParameters) SetLevel(l Level) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a58369c3a8a986935b572df5aa6361ce2
func (cp *CodecParameters) MediaType() MediaType { _ = "STUB: not implemented"; return *new(MediaType) }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a58369c3a8a986935b572df5aa6361ce2
func (cp *CodecParameters) SetMediaType(t MediaType) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#abee943e65d98f9763fa6602a356e774f
func (cp *CodecParameters) PixelFormat() PixelFormat {
	_ = "STUB: not implemented"
	return *new(PixelFormat)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#abee943e65d98f9763fa6602a356e774f
func (cp *CodecParameters) SetPixelFormat(f PixelFormat) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a6b13b8a226ed923085718cd1323bfcb5
func (cp *CodecParameters) Profile() Profile { _ = "STUB: not implemented"; return *new(Profile) }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a6b13b8a226ed923085718cd1323bfcb5
func (cp *CodecParameters) SetProfile(p Profile) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/group__lavc__core.html#ga7f9d1f2fbf0978fc1ddc2fe196f29fa4
func (cp *CodecParameters) ProfileName() string { _ = "STUB: not implemented"; return "" }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a7d6ef91120ffe80040c699e747a1ad68
func (cp *CodecParameters) SampleAspectRatio() Rational {
	_ = "STUB: not implemented"
	return *new(Rational)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a7d6ef91120ffe80040c699e747a1ad68
func (cp *CodecParameters) SetSampleAspectRatio(r Rational) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#ad54da9241deabb3601e6e0e8fa832c19
func (cp *CodecParameters) SideData() *PacketSideData { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#abee943e65d98f9763fa6602a356e774f
func (cp *CodecParameters) SampleFormat() SampleFormat {
	_ = "STUB: not implemented"
	return *new(SampleFormat)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#abee943e65d98f9763fa6602a356e774f
func (cp *CodecParameters) SetSampleFormat(f SampleFormat) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#abfc9b0aa975206f7e77a125e6b78536e
func (cp *CodecParameters) SampleRate() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#abfc9b0aa975206f7e77a125e6b78536e
func (cp *CodecParameters) SetSampleRate(r int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a51639f88aef9f4f283f538a0c033fbb8
func (cp *CodecParameters) Width() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVCodecParameters.html#a51639f88aef9f4f283f538a0c033fbb8
func (cp *CodecParameters) SetWidth(w int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/group__lavc__core.html#ga506c1c185ac48bb0086c61e267fc085c
func (cp *CodecParameters) FromCodecContext(cc *CodecContext) error {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/group__lavc__core.html#ga8a4998c9d1695abb01d379539d313227
func (cp *CodecParameters) ToCodecContext(cc *CodecContext) error {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/group__lavc__core.html#ga6d02e640ccc12c783841ce51d09b9fa7
func (cp *CodecParameters) Copy(dst *CodecParameters) error { _ = "STUB: not implemented"; return nil }
