package astiav

//#include <libavutil/display.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/group__lavu__video__display.html
type DisplayMatrix [9]uint32

func newDisplayMatrixFromBytes(b []byte) (m *DisplayMatrix, err error) {
	_ = "STUB: not implemented"
	// Check length
	return nil, nil
}

// Create display matrix

// Loop

// https://ffmpeg.org/doxygen/8.0/group__lavu__video__display.html#ga5964303bfe085ad33683bc2454768d4a
func NewDisplayMatrixFromRotation(angle float64) *DisplayMatrix {
	_ = "STUB: not implemented"
	return nil
}

func (m DisplayMatrix) bytes() []byte { _ = "STUB: not implemented"; return nil }

// Rotation is a clockwise angle
// https://ffmpeg.org/doxygen/8.0/group__lavu__video__display.html#gaac2ea94d3f66496c758349450b5b0217
func (m DisplayMatrix) Rotation() float64 { _ = "STUB: not implemented"; return 0 }
