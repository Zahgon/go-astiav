package astiav

//#include <libavcodec/avcodec.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVPacket.html
type Packet struct {
	c *C.AVPacket
}

func newPacketFromC(c *C.AVPacket) *Packet { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/group__lavc__packet.html#gaaf85aa950695631e0217a16062289b66
func AllocPacket() *Packet { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVPacket.html#aaf4fe58dfcc7c232c1f2268b539d8367
func (p *Packet) Data() []byte { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVPacket.html#a85dbbd306b44b02390cd91c45e6a0f76
func (p *Packet) Dts() int64 { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVPacket.html#a85dbbd306b44b02390cd91c45e6a0f76
func (p *Packet) SetDts(v int64) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVPacket.html#a622e758be29fd500aed0ffdc069550f7
func (p *Packet) Duration() int64 { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVPacket.html#a622e758be29fd500aed0ffdc069550f7
func (p *Packet) SetDuration(d int64) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVPacket.html#a437be96a9da675f12caa228a9c81bd82
func (p *Packet) Flags() PacketFlags { _ = "STUB: not implemented"; return *new(PacketFlags) }

// https://ffmpeg.org/doxygen/8.0/structAVPacket.html#a437be96a9da675f12caa228a9c81bd82
func (p *Packet) SetFlags(f PacketFlags) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVPacket.html#ab5793d8195cf4789dfb3913b7a693903
func (p *Packet) Pos() int64 { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVPacket.html#ab5793d8195cf4789dfb3913b7a693903
func (p *Packet) SetPos(v int64) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVPacket.html#a73bde0a37f3b1efc839f11295bfbf42a
func (p *Packet) Pts() int64 { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVPacket.html#a73bde0a37f3b1efc839f11295bfbf42a
func (p *Packet) SetPts(v int64) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVPacket.html#ac55bfef91c33f02704ba76518d0f294c
func (p *Packet) SideData() *PacketSideData { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/structAVPacket.html#a4d1ea19f63eb107111fd650ca514d1f4
func (p *Packet) Size() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVPacket.html#a4d1ea19f63eb107111fd650ca514d1f4
func (p *Packet) SetSize(s int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/structAVPacket.html#a0d1cb9b5a32b00fb6edc81ea3aae2a49
func (p *Packet) StreamIndex() int { _ = "STUB: not implemented"; return 0 }

// https://ffmpeg.org/doxygen/8.0/structAVPacket.html#a0d1cb9b5a32b00fb6edc81ea3aae2a49
func (p *Packet) SetStreamIndex(i int) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/group__lavc__packet.html#ga1066464e7cdd1f215df6940db94e5d8e
func (p *Packet) Free() { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/group__lavc__packet.html#gacbe3e51cf411a7003d706127dc48cbb1
func (p *Packet) Clone() *Packet { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/group__lavc__packet.html#gade00f67930f4e2a3401b67b701d5b3a2
func (p *Packet) CopyProperties(src *Packet) error { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/group__lavc__packet.html#ga8a6deff6c1809029037ffd760db3e0d4
func (p *Packet) MakeReferenceCounted() error { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/group__lavc__packet.html#gaaa304ffdab83984ac995d134e4298d4b
func (p *Packet) MakeWritable() error { _ = "STUB: not implemented"; return nil }

func (p *Packet) IsWritable() bool { _ = "STUB: not implemented"; return false }

// https://ffmpeg.org/doxygen/8.0/group__lavc__packet.html#gadfa708660b85a56749c753124de2da7d
func (p *Packet) AllocPayload(s int) error { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/group__lavc__packet.html#gadb05d71fa2ea7b7fd3e8cfc6d9065a47
func (p *Packet) Ref(src *Packet) error { _ = "STUB: not implemented"; return nil }

// https://ffmpeg.org/doxygen/8.0/group__lavc__packet.html#ga63d5a489b419bd5d45cfd09091cbcbc2
func (p *Packet) Unref() { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/group__lavc__packet.html#ga91dbb1359f99547adb544ee96a406b21
func (p *Packet) MoveRef(src *Packet) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/group__lavc__packet.html#gae5c86e4d93f6e7aa62ef2c60763ea67e
func (p *Packet) RescaleTs(src, dst Rational) { _ = "STUB: not implemented"; return }

// https://ffmpeg.org/doxygen/8.0/group__lavc__packet.html#ga7ca877e1f0ded89a27199b65e9a077dc
func (p *Packet) FromData(data []byte) (err error) {
	_ = "STUB: not implemented"
	// Create buf
	return nil
}

// Make sure to free buf in case of error

// Copy

// From data
