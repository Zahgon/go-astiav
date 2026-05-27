package astiav

//#include <libavfilter/avfilter.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVFilter.html
type Filter struct {
	c *C.AVFilter
}

func newFilterFromC(c *C.AVFilter) *Filter { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/group__lavfi.html#gadd774ec49e50edf00158248e1bfe4ae6
func FindFilterByName(n string) *Filter { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVFilter.html#a632c76418742ad4f4dccbd4db40badd0
func (f *Filter) Flags() FilterFlags { _ = "STUB: not implemented"; return *new(FilterFlags) }

// https://ffmpeg.org/doxygen/8.0/structAVFilter.html#a28a4776f344f91055f42a4c2a1b15c0c
func (f *Filter) Name() string { _ = "STUB: not implemented"; return "" }

// https://ffmpeg.org/doxygen/8.0/structAVFilter.html#afb208213ea814c722279962fb0228241
func (f *Filter) Description() string { _ = "STUB: not implemented"; return "" }

func (f *Filter) String() string {
	_ = "STUB: not implemented"

	// https://ffmpeg.org/doxygen/8.0/group__lavfi.html#ga54dd15771603f3406c124259595e142b
	return ""
}

func (f *Filter) NbInputs() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/group__lavfi.html#ga54dd15771603f3406c124259595e142b
func (f *Filter) NbOutputs() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVFilter.html#ad311151fe6e8c87a89f895bef7c8b98b
func (f *Filter) Inputs() (ps []*FilterPad) { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVFilter.html#ad0608786fa3e1ca6e4cc4b67039f77d7
func (f *Filter) Outputs() (ps []*FilterPad) { _ = "STUB: not implemented"; return nil }
