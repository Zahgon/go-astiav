package astiav

//#include <libavcodec/avcodec.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVPacketSideData.html
// https://ffmpeg.org/doxygen/8.0/group__lavc__packet__side__data.html#ga9a80bfcacc586b483a973272800edb97
type PacketSideData struct {
	sd   **C.AVPacketSideData
	size *C.int
}

func newPacketSideDataFromC(sd **C.AVPacketSideData, size *C.int) *PacketSideData {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/group__lavc__packet__side__data.html#gga9a80bfcacc586b483a973272800edb97aab8c149a1e6c67aad340733becec87e1
func (d *PacketSideData) DisplayMatrix() *packetSideDataDisplayMatrix {
	_ = "STUB: not implemented"
	return nil
}

type packetSideDataDisplayMatrix struct {
	d *PacketSideData
}

func newPacketSideDataDisplayMatrix(d *PacketSideData) *packetSideDataDisplayMatrix {
	_ = "STUB: not implemented"
	return nil
}

func (d *packetSideDataDisplayMatrix) Add(m *DisplayMatrix) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *packetSideDataDisplayMatrix) Get() (*DisplayMatrix, bool) {
	_ = "STUB: not implemented"
	return nil, false
}

// https://ffmpeg.org/doxygen/8.0/group__lavc__packet__side__data.html#gga9a80bfcacc586b483a973272800edb97a2093332d8086d25a04942ede61007f6a
func (d *PacketSideData) SkipSamples() *packetSideDataSkipSamples {
	_ = "STUB: not implemented"
	return nil
}

type packetSideDataSkipSamples struct {
	d *PacketSideData
}

func newPacketSideDataSkipSamples(d *PacketSideData) *packetSideDataSkipSamples {
	_ = "STUB: not implemented"
	return nil
}

func (d *packetSideDataSkipSamples) Add(ss *SkipSamples) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *packetSideDataSkipSamples) Get() (*SkipSamples, bool) {
	_ = "STUB: not implemented"
	return nil, false
}

// https://ffmpeg.org/doxygen/8.0/group__lavc__packet__side__data.html#gad208a666db035802403ea994912a83db
func (d *PacketSideData) addBytes(t C.enum_AVPacketSideDataType, b []byte) error {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/group__lavc__packet__side__data.html#ga61a3a0fba92a308208c8ab957472d23c
func (d *PacketSideData) getBytes(t C.enum_AVPacketSideDataType) []byte {
	_ = "STUB: not implemented"
	return nil
}
