package astiav

//#include <libavfilter/avfilter.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVFilterChain.html
type FilterChain struct {
	c *C.AVFilterChain
}

func newFilterChainFromC(c *C.AVFilterChain) *FilterChain { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVFilterChain.html#aedebb337fac024e27b499fb3a0321f3e
func (fc *FilterChain) Filters() (fs []*FilterParams) { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVFilterChain.html#abacf5280bd6db0d37a304b0dd0b6c54d
func (fc *FilterChain) NbFilters() int { _ = "STUB: not implemented"; return 0 }
