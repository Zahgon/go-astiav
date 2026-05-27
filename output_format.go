package astiav

//#include <libavformat/avformat.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVOutputFormat.html
type OutputFormat struct {
	c *C.AVOutputFormat
}

func newOutputFormatFromC(c *C.AVOutputFormat) *OutputFormat { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/group__lavf__encoding.html#ga00bceb049f2b20716e2f36ebc990a350
func FindOutputFormat(name string) *OutputFormat { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVOutputFormat.html#aad55a00e728a020c1dcfaaf695320445
func (f *OutputFormat) Flags() IOFormatFlags { _ = "STUB: not implemented"; return *new(IOFormatFlags) }

// https://ffmpeg.org/doxygen/8.0/structAVOutputFormat.html#ac3abc5f47f3465b6b7eec89c9476351c
func (f *OutputFormat) Name() string { _ = "STUB: not implemented"; return "" }

// https://ffmpeg.org/doxygen/8.0/structAVOutputFormat.html#a4ff98d90aac0047a204a35a758a363fc
func (f *OutputFormat) LongName() string { _ = "STUB: not implemented"; return "" }

func (f *OutputFormat) String() string { _ = "STUB: not implemented"; return "" }
