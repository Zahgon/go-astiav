package astiav

//#include <libavcodec/bsf.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVBSFContext.html
type BitStreamFilterContext struct {
	c *C.AVBSFContext
}

func newBSFContextFromC(c *C.AVBSFContext) *BitStreamFilterContext {
	_ = "STUB: not implemented"
	return nil
}

var _ Classer = (*BitStreamFilterContext)(nil)

// https://ffmpeg.org/doxygen/8.0/group__lavc__bsf.html#ga7da65af303e20c9546e15ec266b182c1
func AllocBitStreamFilterContext(f *BitStreamFilter) (*BitStreamFilterContext, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// https://ffmpeg.org/doxygen/8.0/structAVBSFContext.html#aa5d5018816daac804414c459ec8a1c5c
func (bsfc *BitStreamFilterContext) Class() *Class { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/group__lavc__bsf.html#ga242529d54013acf87e94273d298a5ff2
func (bsfc *BitStreamFilterContext) Initialize() error { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVBSFContext.html#a5c799e50f572340b69d4c79cda8f2de9
func (bsfc *BitStreamFilterContext) PrivateData() *PrivateData {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/group__lavc__bsf.html#gaada9ea8f08d3dcf23c14564dbc88992c
func (bsfc *BitStreamFilterContext) SendPacket(p *Packet) error {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/group__lavc__bsf.html#ga7fffb6c87b91250956e7a2367af56b38
func (bsfc *BitStreamFilterContext) ReceivePacket(p *Packet) error {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/group__lavc__bsf.html#ga08d53431e76355f88e27763b1940df4f
func (bsfc *BitStreamFilterContext) Free() {
	_ = "STUB: not implemented"

	// Make sure to clone the classer before freeing the object since
	// the C free method may reset the pointer
	return
}

// Make sure to remove from classers after freeing the object since
// the C free method may use methods needing the classer

// https://ffmpeg.org/doxygen/8.0/structAVBSFContext.html#ad75adf988c00f89202099c87ea39f0db
func (bsfc *BitStreamFilterContext) InputTimeBase() Rational {
	_ = "STUB: not implemented"
	return *new(Rational)
}

// https://ffmpeg.org/doxygen/8.0/structAVBSFContext.html#ad75adf988c00f89202099c87ea39f0db
func (bsfc *BitStreamFilterContext) SetInputTimeBase(r Rational) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVBSFContext.html#a702ace639b8193475cf0a12ebdebd738
func (bsfc *BitStreamFilterContext) InputCodecParameters() *CodecParameters {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/structAVBSFContext.html#ab58f8c37eec197e0f30d17d60959a60d
func (bsfc *BitStreamFilterContext) OutputCodecParameters() *CodecParameters {
	_ = "STUB: not implemented"
	return nil
}
