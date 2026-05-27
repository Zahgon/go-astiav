package astiav

//#include <libavformat/avformat.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVStream.html
type Stream struct {
	c *C.AVStream
}

func newStreamFromC(c *C.AVStream) *Stream { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a946e1e9b89eeeae4cab8a833b482c1ad
func (s *Stream) AvgFrameRate() Rational { _ = "STUB: not implemented"; return *new(Rational) }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a946e1e9b89eeeae4cab8a833b482c1ad
func (s *Stream) SetAvgFrameRate(r Rational) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a4737d8b012827558f55a6f559b253496
func (s *Stream) Class() *Class { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a12826d21779289356722971d362c583c
func (s *Stream) CodecParameters() *CodecParameters { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a492fcecc45dbbd8da51edd0124e9dd30
func (s *Stream) Discard() Discard { _ = "STUB: not implemented"; return *new(Discard) }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a492fcecc45dbbd8da51edd0124e9dd30
func (s *Stream) SetDiscard(d Discard) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#aea05abdb8e45405048d7923a68c23ef5
func (s *Stream) DispositionFlags() DispositionFlags {
	_ = "STUB: not implemented"
	return *new(DispositionFlags)
}

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#aea05abdb8e45405048d7923a68c23ef5
func (s *Stream) SetDispositionFlags(f DispositionFlags) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a4e04af7a5a4d8298649850df798dd0bc
func (s *Stream) Duration() int64 { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#ab76e176c2a1d1ff09ec9c0bb88dc25e9
func (s *Stream) EventFlags() StreamEventFlags {
	_ = "STUB: not implemented"
	return *new(StreamEventFlags)
}

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#ab76e176c2a1d1ff09ec9c0bb88dc25e9
func (s *Stream) SetEventFlags(eventFlags StreamEventFlags) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a6873ed62f196c24e8bf282609231786f
func (s *Stream) ID() int {
	_ = "STUB: not implemented"

	// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a6873ed62f196c24e8bf282609231786f
	return 0
}

func (s *Stream) SetID(i int) {
	_ = "STUB: not implemented"

	// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a6ca823054632821e085377f7d371a2d1
	return
}

func (s *Stream) Index() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a6ca823054632821e085377f7d371a2d1
func (s *Stream) SetIndex(i int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a50d250a128a3da9ce3d135e84213fb82
func (s *Stream) Metadata() *Dictionary { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a50d250a128a3da9ce3d135e84213fb82
func (s *Stream) SetMetadata(d *Dictionary) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a4382c3064df1c9eb232ac198dec067f9
func (s *Stream) NbFrames() int64 { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a6cdb0c90a69899f4e1e54704bb654936
func (s *Stream) PTSWrapBits() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a6cdb0c90a69899f4e1e54704bb654936
func (s *Stream) SetPTSWrapBits(bits int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#ad63fb11cc1415e278e09ddc676e8a1ad
func (s *Stream) RFrameRate() Rational { _ = "STUB: not implemented"; return *new(Rational) }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#ad63fb11cc1415e278e09ddc676e8a1ad
func (s *Stream) SetRFrameRate(r Rational) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a3f19c60ac6da237cd10e4d97150c118e
func (s *Stream) SampleAspectRatio() Rational { _ = "STUB: not implemented"; return *new(Rational) }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a3f19c60ac6da237cd10e4d97150c118e
func (s *Stream) SetSampleAspectRatio(r Rational) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a7c67ae70632c91df8b0f721658ec5377
func (s *Stream) StartTime() int64 { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a7c67ae70632c91df8b0f721658ec5377
func (s *Stream) SetStartTime(startTime int64) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a9db755451f14e2bf590d4b85d82b32e6
func (s *Stream) TimeBase() Rational { _ = "STUB: not implemented"; return *new(Rational) }

// https://ffmpeg.org/doxygen/8.0/structAVStream.html#a9db755451f14e2bf590d4b85d82b32e6
func (s *Stream) SetTimeBase(r Rational) { _ = "STUB: not implemented"; return }
