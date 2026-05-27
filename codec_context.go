package astiav

//#include "codec_context.h"
import "C"
import (
	"sync"
	"unsafe"
)

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html
type CodecContext struct {
	c *C.AVCodecContext
}

func newCodecContextFromC(c *C.AVCodecContext) *CodecContext { _ = "STUB: not implemented"; return nil }

var _ Classer = (*CodecContext)(nil)

// https://ffmpeg.org/doxygen/8.0/group__lavc__core.html#gae80afec6f26df6607eaacf39b561c315
func AllocCodecContext(c *Codec) *CodecContext { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/group__lavc__core.html#gaf869d0829ed607cec3a4a02a1c7026b3
func (cc *CodecContext) Free() { _ = "STUB: not implemented"; return }

// Make sure to clone the classer before freeing the object since
// the C free method may reset the pointer

// Make sure to remove from classers after freeing the object since
// the C free method may use methods needing the classer

func (cc *CodecContext) String() string { _ = "STUB: not implemented"; return "" }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a6b53fda85ad61baa345edbd96cb8a33c
func (cc *CodecContext) BitRate() int64 { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a6b53fda85ad61baa345edbd96cb8a33c
func (cc *CodecContext) SetBitRate(bitRate int64) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a167ff73c67960acf2d5ca73d93e13f64
func (cc *CodecContext) ChannelLayout() ChannelLayout {
	_ = "STUB: not implemented"
	return *new(ChannelLayout)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a167ff73c67960acf2d5ca73d93e13f64
func (cc *CodecContext) SetChannelLayout(l ChannelLayout) { _ = "STUB: not implemented"; return }

//nolint: errcheck

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#ac60a0209642b5d74068cab0ac35a78b2
func (cc *CodecContext) ChromaLocation() ChromaLocation {
	_ = "STUB: not implemented"
	return *new(ChromaLocation)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a90622d3af2a9abba986a1c9f7ca21b16
func (cc *CodecContext) Class() *Class { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#adc5f65d6099fd8339c1580c091777223
func (cc *CodecContext) CodecID() CodecID { _ = "STUB: not implemented"; return *new(CodecID) }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a3a41b3e5bde23b877799f6e72dac8ef3
func (cc *CodecContext) ColorPrimaries() ColorPrimaries {
	_ = "STUB: not implemented"
	return *new(ColorPrimaries)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a3a41b3e5bde23b877799f6e72dac8ef3
func (cc *CodecContext) SetColorPrimaries(p ColorPrimaries) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a255bf7100a4ba6dcb6ee5d87740a4f35
func (cc *CodecContext) ColorRange() ColorRange { _ = "STUB: not implemented"; return *new(ColorRange) }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a255bf7100a4ba6dcb6ee5d87740a4f35
func (cc *CodecContext) SetColorRange(r ColorRange) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a8cd8caa7d40319324ce3d879a2edbd9f
func (cc *CodecContext) ColorSpace() ColorSpace { _ = "STUB: not implemented"; return *new(ColorSpace) }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a8cd8caa7d40319324ce3d879a2edbd9f
func (cc *CodecContext) SetColorSpace(s ColorSpace) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#ab649e8c599f5a0e2a30448e67a36deb6
func (cc *CodecContext) ColorTransferCharacteristic() ColorTransferCharacteristic {
	_ = "STUB: not implemented"
	return *new(ColorTransferCharacteristic)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#ab649e8c599f5a0e2a30448e67a36deb6
func (cc *CodecContext) SetColorTransferCharacteristic(tc ColorTransferCharacteristic) {
	_ = "STUB: not implemented"
	return
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#af9978d9bd6ac80a494ef1b78fe1d004f
func (cc *CodecContext) ErrorRecognitionFlags() ErrorRecognitionFlags {
	_ = "STUB: not implemented"
	return *new(ErrorRecognitionFlags)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#af9978d9bd6ac80a494ef1b78fe1d004f
func (cc *CodecContext) SetErrorRecognitionFlags(fs ErrorRecognitionFlags) {
	_ = "STUB: not implemented"
	return
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#abe964316aaaa61967b012efdcced79c4
func (cc *CodecContext) ExtraData() []byte { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#abe964316aaaa61967b012efdcced79c4
func (cc *CodecContext) SetExtraData(b []byte) error { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#abb01e291550fa3fb96188af4d494587e
func (cc *CodecContext) Flags() CodecContextFlags {
	_ = "STUB: not implemented"
	return *new(CodecContextFlags)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#abb01e291550fa3fb96188af4d494587e
func (cc *CodecContext) SetFlags(fs CodecContextFlags) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a1944f9a4f8f2e123c087e1fe7613d571
func (cc *CodecContext) Flags2() CodecContextFlags2 {
	_ = "STUB: not implemented"
	return *new(CodecContextFlags2)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a1944f9a4f8f2e123c087e1fe7613d571
func (cc *CodecContext) SetFlags2(fs CodecContextFlags2) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a4d08b297e97eefd66c714df4fff493c8
func (cc *CodecContext) Framerate() Rational { _ = "STUB: not implemented"; return *new(Rational) }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a4d08b297e97eefd66c714df4fff493c8
func (cc *CodecContext) SetFramerate(f Rational) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#aec57f0d859a6df8b479cd93ca3a44a33
func (cc *CodecContext) FrameSize() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a9b6b3f1fcbdcc2ad9f4dbb4370496e38
func (cc *CodecContext) GopSize() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a9b6b3f1fcbdcc2ad9f4dbb4370496e38
func (cc *CodecContext) SetGopSize(gopSize int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a0449afd803eb107bd4dbc8b5ea22e363
func (cc *CodecContext) Height() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a0449afd803eb107bd4dbc8b5ea22e363
func (cc *CodecContext) SetHeight(height int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a6927dc652ae6241f1dfdbad4e12d3a40
func (cc *CodecContext) Level() Level {
	_ = "STUB: not implemented"
	return *

	// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a6927dc652ae6241f1dfdbad4e12d3a40
	new(Level)
}

func (cc *CodecContext) SetLevel(l Level) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a3f99ca3115c44e6d7772c9384faf15e6
func (cc *CodecContext) MediaType() MediaType { _ = "STUB: not implemented"; return *new(MediaType) }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a0425c77b3d06d71e5db88b1d7e1b37f2
func (cc *CodecContext) PixelFormat() PixelFormat {
	_ = "STUB: not implemented"
	return *new(PixelFormat)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a0425c77b3d06d71e5db88b1d7e1b37f2
func (cc *CodecContext) SetPixelFormat(pixFmt PixelFormat) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#af3379123060ad8cc9c321c29af4f8360
func (cc *CodecContext) PrivateData() *PrivateData { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a7abe7095de73df98df4895bf9e25fc6b
func (cc *CodecContext) Profile() Profile { _ = "STUB: not implemented"; return *new(Profile) }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a7abe7095de73df98df4895bf9e25fc6b
func (cc *CodecContext) SetProfile(p Profile) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a3f63bc9141e25bf7f1cda0cef7cd4a60
func (cc *CodecContext) Qmin() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a3f63bc9141e25bf7f1cda0cef7cd4a60
func (cc *CodecContext) SetQmin(qmin int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a5252d34fbce300228d4dbda19a8c3293
func (cc *CodecContext) SampleAspectRatio() Rational {
	_ = "STUB: not implemented"
	return *new(Rational)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a5252d34fbce300228d4dbda19a8c3293
func (cc *CodecContext) SetSampleAspectRatio(r Rational) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a1bdba69ea111e2a9d03fdaa7a46a4c45
func (cc *CodecContext) SampleFormat() SampleFormat {
	_ = "STUB: not implemented"
	return *new(SampleFormat)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a1bdba69ea111e2a9d03fdaa7a46a4c45
func (cc *CodecContext) SetSampleFormat(f SampleFormat) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a8ff0b000c463361e234af48d03aadfc0
func (cc *CodecContext) SampleRate() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a8ff0b000c463361e234af48d03aadfc0
func (cc *CodecContext) SetSampleRate(sampleRate int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a3090804569341ca235e3adbdc03318d2
func (cc *CodecContext) StrictStdCompliance() StrictStdCompliance {
	_ = "STUB: not implemented"
	return *new(StrictStdCompliance)
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a3090804569341ca235e3adbdc03318d2
func (cc *CodecContext) SetStrictStdCompliance(c StrictStdCompliance) {
	_ = "STUB: not implemented"
	return
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#ab7bfeb9fa5840aac090e2b0bd0ef7589
func (cc *CodecContext) TimeBase() Rational { _ = "STUB: not implemented"; return *new(Rational) }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#ab7bfeb9fa5840aac090e2b0bd0ef7589
func (cc *CodecContext) SetTimeBase(r Rational) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#aa852b6227d0778b62e9cc4034ad3720c
func (cc *CodecContext) ThreadCount() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#aa852b6227d0778b62e9cc4034ad3720c
func (cc *CodecContext) SetThreadCount(threadCount int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a7651614f4309122981d70e06a4b42fcb
func (cc *CodecContext) ThreadType() ThreadType { _ = "STUB: not implemented"; return *new(ThreadType) }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a7651614f4309122981d70e06a4b42fcb
func (cc *CodecContext) SetThreadType(t ThreadType) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a0d8f46461754e8abea0847dcbc41b956
func (cc *CodecContext) Width() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a0d8f46461754e8abea0847dcbc41b956
func (cc *CodecContext) SetWidth(width int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/group__lavc__core.html#ga11f785a188d7d9df71621001465b0f1d
func (cc *CodecContext) Open(c *Codec, d *Dictionary) error { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/group__lavc__decoding.html#ga5b8eff59cf259747cf0b31563e38ded6
func (cc *CodecContext) ReceivePacket(p *Packet) error { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/group__lavc__decoding.html#ga58bc4bf1e0ac59e27362597e467efff3
func (cc *CodecContext) SendPacket(p *Packet) error { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/group__lavc__decoding.html#ga11e6542c4e66d3028668788a1a74217c
func (cc *CodecContext) ReceiveFrame(f *Frame) error { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/group__lavc__decoding.html#ga9395cb802a5febf1f00df31497779169
func (cc *CodecContext) SendFrame(f *Frame) error { _ = "STUB: not implemented"; return nil }

func (cc *CodecContext) ToCodecParameters(cp *CodecParameters) error {
	_ = "STUB: not implemented"
	return nil
}

func (cc *CodecContext) FromCodecParameters(cp *CodecParameters) error {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#acf8113e490f9e7b57465e65af9c0c75c
func (cc *CodecContext) SetHardwareDeviceContext(hdc *HardwareDeviceContext) {
	_ = "STUB: not implemented"
	return
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a3bac44bb0b016ab838780cc19ac277d6
func (cc *CodecContext) HardwareFramesContext() *HardwareFramesContext {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a3bac44bb0b016ab838780cc19ac277d6
func (cc *CodecContext) SetHardwareFramesContext(hfc *HardwareFramesContext) {
	_ = "STUB: not implemented"
	return
}

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#ad2f772bd948d8f3be4d674a3a52ee00e
func (cc *CodecContext) ExtraHardwareFrames() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#ad2f772bd948d8f3be4d674a3a52ee00e
func (cc *CodecContext) SetExtraHardwareFrames(n int) { _ = "STUB: not implemented"; return }

func (cc *CodecContext) UnsafePointer() unsafe.Pointer {
	_ = "STUB: not implemented"
	return *new(unsafe.Pointer)
}

type CodecContextPixelFormatCallback func(pfs []PixelFormat) PixelFormat

var (
	codecContextPixelFormatCallbacks      = make(map[*C.AVCodecContext]CodecContextPixelFormatCallback)
	codecContextPixelFormatCallbacksMutex = &sync.Mutex{}
)

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a360a2b8508a67c4234d97f4c13ba1bb5
func (cc *CodecContext) SetPixelFormatCallback(c CodecContextPixelFormatCallback) {
	_ = "STUB: not implemented"
	// Lock
	return
}

// Update callback

//export goAstiavCodecContextGetFormat
func goAstiavCodecContextGetFormat(cc *C.AVCodecContext, pfsCPtr *C.enum_AVPixelFormat, pfsCSize C.int) C.enum_AVPixelFormat {
	_ = "STUB: not implemented"
	// Lock
	return *new(C.enum_AVPixelFormat)
}

// Get callback

// Get pixel formats

// Callback

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a3e5334a611a3e2a6a653805bb9e2d4d4
func (cc *CodecContext) MaxBFrames() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a3e5334a611a3e2a6a653805bb9e2d4d4
func (cc *CodecContext) SetMaxBFrames(n int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#aa2b5582f1a360534310b686cc3f7c668
func (cc *CodecContext) RateControlMaxRate() int64 { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#aa2b5582f1a360534310b686cc3f7c668
func (cc *CodecContext) SetRateControlMaxRate(n int64) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#ac265c70b89e87455ec05eb2978def81b
func (cc *CodecContext) RateControlMinRate() int64 { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#ac265c70b89e87455ec05eb2978def81b
func (cc *CodecContext) SetRateControlMinRate(n int64) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a15000607a7e2371162348bb35b0184c1
func (cc *CodecContext) RateControlBufferSize() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVCodecContext.html#a15000607a7e2371162348bb35b0184c1
func (cc *CodecContext) SetRateControlBufferSize(n int) { _ = "STUB: not implemented"; return }
