package astiav

//#include <libavformat/avformat.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVProgram.html
type Program struct {
	c  *C.AVProgram
	fc *FormatContext
}

func newProgramFromC(c *C.AVProgram, fc *FormatContext) *Program {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/avformat_8c.html#ae1eb83cf16060217c805e61f0f62fa4e
func (p *Program) AddStream(s *Stream) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVProgram.html#a10cc799a98b37335e820b0bdb386eb95
func (p *Program) ID() int {
	_ = "STUB: not implemented"

	// https://ffmpeg.org/doxygen/8.0/structAVProgram.html#a10cc799a98b37335e820b0bdb386eb95
	return 0
}

func (p *Program) SetID(i int) {
	_ = "STUB: not implemented"

	// https://ffmpeg.org/doxygen/8.0/structAVProgram.html#a136cf29d2aa5b0e4c6d743406c5e39d1
	return
}

func (p *Program) NbStreams() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVProgram.html#a7967d41af4812ed61a28762e988c7a02
func (p *Program) Streams() (ss []*Stream) { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVProgram.html#a9c7a07c08a1f960aaa49f3f47633af5c
func (p *Program) Discard() Discard { _ = "STUB: not implemented"; return *new(Discard) }

// https://ffmpeg.org/doxygen/8.0/structAVProgram.html#a9c7a07c08a1f960aaa49f3f47633af5c
func (p *Program) SetDiscard(d Discard) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVProgram.html#ae9dab38d4694e3da9cba0f882f4e43d3
func (p *Program) Metadata() *Dictionary { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVProgram.html#ae9dab38d4694e3da9cba0f882f4e43d3
func (p *Program) SetMetadata(d *Dictionary) {
	_ = "STUB: not implemented"

	// https://ffmpeg.org/doxygen/8.0/structAVProgram.html#a4c1539ea3c98da979b95a59a3ea163cb
	return
}

func (p *Program) ProgramNumber() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVProgram.html#a4c1539ea3c98da979b95a59a3ea163cb
func (p *Program) SetProgramNumber(n int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVProgram.html#a02011963a63c291c6dc6d4eefa56cd69
func (p *Program) PmtPid() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVProgram.html#a02011963a63c291c6dc6d4eefa56cd69
func (p *Program) SetPmtPid(n int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVProgram.html#a7e026323df87e84a72ec5e5c8ce341a5
func (p *Program) PcrPid() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVProgram.html#a7e026323df87e84a72ec5e5c8ce341a5
func (p *Program) SetPcrPid(n int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVProgram.html#a2276db4d51695120664d527f20b7c532
func (p *Program) StartTime() int64 { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVProgram.html#a5a7795c918153d0f64d68a838e172db4
func (p *Program) EndTime() int64 { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVProgram.html#a7e539e286876577e158039f6e7678452
func (p *Program) PtsWrapReference() int64 { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVProgram.html#aa3f8af78093a910ff766ac5af381758b
func (p *Program) PtsWrapBehavior() int { _ = "STUB: not implemented"; return 0 }
