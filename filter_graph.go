package astiav

//#include <libavfilter/avfilter.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVFilterGraph.html
type FilterGraph struct {
	c *C.AVFilterGraph
	// We need to store filter contexts to clean classer once filter graph is freed
	fcs []*FilterContext
}

func newFilterGraphFromC(c *C.AVFilterGraph) *FilterGraph { _ = "STUB: not implemented"; return nil }

var _ Classer = (*FilterGraph)(nil)

// https://ffmpeg.org/doxygen/8.0/group__lavfi.html#ga6c778454b86f845805ffd814b4ce51d4
func AllocFilterGraph() *FilterGraph { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/group__lavfi.html#ga871684449dac05050df238a18d0d493b
func (g *FilterGraph) Free() {
	_ = "STUB: not implemented"

	// Make sure to clone the classer before freeing the object since
	// the C free method may reset the pointer
	return
}

// Make sure to remove from classers after freeing the object since
// the C free method may use methods needing the classer

// https://ffmpeg.org/doxygen/8.0/group__lavfi.html#gadb442aca4e5a8c3ba740f6049f0a288b
func (g *FilterGraph) String() string { _ = "STUB: not implemented"; return "" }

// https://ffmpeg.org/doxygen/8.0/structAVFilterGraph.html#af00925dd69b474fac48887efc0e1ac94
func (g *FilterGraph) Class() *Class { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVFilterGraph.html#ac28dcbf76e6fdd800295a2738d41660e
func (g *FilterGraph) ThreadCount() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVFilterGraph.html#ac28dcbf76e6fdd800295a2738d41660e
func (g *FilterGraph) SetThreadCount(threadCount int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVFilterGraph.html#a7fd96bbd6d1a3b730681dc0bf5107a5e
func (g *FilterGraph) ThreadType() ThreadType { _ = "STUB: not implemented"; return *new(ThreadType) }

// https://ffmpeg.org/doxygen/8.0/structAVFilterGraph.html#a7fd96bbd6d1a3b730681dc0bf5107a5e
func (g *FilterGraph) SetThreadType(t ThreadType) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/group__lavfi.html#gac0788a9ab6966dba9318b5d5c7524fea
func (g *FilterGraph) NewBuffersinkFilterContext(f *Filter, name string) (*BuffersinkFilterContext, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// https://ffmpeg.org/doxygen/8.0/group__lavfi.html#gaa9af17ecf4c5c87307b57cf08411088b
func (g *FilterGraph) NewBuffersrcFilterContext(f *Filter, name string) (*BuffersrcFilterContext, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// https://ffmpeg.org/doxygen/8.0/group__lavfi.html#ga34f4ff420bd58da6747a3ff1fbedd001
func (g *FilterGraph) Parse(content string, inputs, outputs *FilterInOut) error {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/group__lavfi.html#ga2ecfd3667219b6cd1e37b7047cc0ef2b
func (g *FilterGraph) ParseSegment(content string) (*FilterGraphSegment, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// https://ffmpeg.org/doxygen/8.0/group__lavfi.html#ga1896c46b7bc6ff1bdb1a4815faa9ad07
func (g *FilterGraph) Configure() error { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/group__lavfi.html#gaaad7850fb5fe26d35e5d371ca75b79e1
func (g *FilterGraph) SendCommand(target, cmd, args string, f FilterCommandFlags) (response string, err error) {
	_ = "STUB: not implemented"
	return "", nil
}

// https://ffmpeg.org/doxygen/8.0/structAVFilterGraph.html#a0ba5c820c760788ea5f8e40c476f9704
func (g *FilterGraph) NbFilters() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVFilterGraph.html#a1dafd3d239f7c2f5e3ac109578ef926d
func (g *FilterGraph) Filters() (fs []*FilterContext) { _ = "STUB: not implemented"; return nil }
