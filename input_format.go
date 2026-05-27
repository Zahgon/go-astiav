package astiav

//#include <libavformat/avformat.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVInputFormat.html
type InputFormat struct {
	c *C.AVInputFormat
}

func newInputFormatFromC(c *C.AVInputFormat) *InputFormat { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/group__lavf__decoding.html#ga40034b6d64d372e1c989e16dde4b459a
func FindInputFormat(name string) *InputFormat { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVInputFormat.html#a1b30f6647d0c2faf38ba8786d7c3a838
func (f *InputFormat) Flags() IOFormatFlags { _ = "STUB: not implemented"; return *new(IOFormatFlags) }

// https://ffmpeg.org/doxygen/8.0/structAVInputFormat.html#a850db3eb225e22b64f3304d72134ca0c
func (f *InputFormat) Name() string { _ = "STUB: not implemented"; return "" }

// https://ffmpeg.org/doxygen/8.0/structAVInputFormat.html#a1f67064a527941944017f1dfe65d3aa9
func (f *InputFormat) LongName() string { _ = "STUB: not implemented"; return "" }

func (f *InputFormat) String() string { _ = "STUB: not implemented"; return "" }
