package astiav

//#include <libavutil/imgutils.h>
//#include <libavutil/samplefmt.h>
//#include <stdlib.h>
//#include "macros.h"
import "C"
import (
	"image"
)

type FrameData struct {
	f frameDataFramer
}

type frameDataFramer interface {
	bytes(align int) ([]byte, error)
	copyPlanes(ps []frameDataPlane) error
	height() int
	pixelFormat() PixelFormat
	planes(b []byte, align int) ([]frameDataPlane, error)
	width() int
}

type frameDataPlane struct {
	bytes    []byte
	linesize int
}

func newFrameData(f frameDataFramer) *FrameData { _ = "STUB: not implemented"; return nil }

func (d *FrameData) Bytes(align int) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil,

		// It's the developer's responsibility to handle frame's writability
		nil
}

func (d *FrameData) SetBytes(b []byte, align int) error {
	_ = "STUB: not implemented"
	// Get planes
	return nil
}

// Copy planes

// Always returns non-premultiplied formats when dealing with alpha channels, however this might not
// always be accurate. In this case, use your own format in .ToImage()
func (d *FrameData) GuessImageFormat() (image.Image, error) {
	_ = "STUB: not implemented"
	return *new(image.Image), nil
}

func (d *FrameData) imageYCbCrSubsampleRatio() image.YCbCrSubsampleRatio {
	_ = "STUB: not implemented"
	return *new(image.YCbCrSubsampleRatio)
}

func (d *FrameData) toImagePix(pix *[]uint8, stride *int, rect *image.Rectangle, planes []frameDataPlane) {
	_ = "STUB: not implemented"
	return
}

func (d *FrameData) toImageYCbCr(y, cb, cr *[]uint8, yStride, cStride *int, subsampleRatio *image.YCbCrSubsampleRatio, rect *image.Rectangle, planes []frameDataPlane) {
	_ = "STUB: not implemented"
	return
}

func (d *FrameData) toImageYCbCrA(y, cb, cr, a *[]uint8, yStride, cStride, aStride *int, subsampleRatio *image.YCbCrSubsampleRatio, rect *image.Rectangle, planes []frameDataPlane) {
	_ = "STUB: not implemented"
	return
}

func (d *FrameData) ToImage(dst image.Image) error {
	_ = "STUB: not implemented"
	// Get bytes
	// Using bytesFromC on f.c.data caused random segfaults
	return nil
}

// Get planes

// Update image

func (d *FrameData) fromImagePix(pix []uint8, stride int) error {
	_ = "STUB: not implemented"
	// Copy planes
	return nil
}

func (d *FrameData) fromImageYCbCr(y, cb, cr []uint8, yStride, cStride int) error {
	_ = "STUB: not implemented"
	// Copy planes
	return nil
}

func (d *FrameData) fromImageYCbCrA(y, cb, cr, a []uint8, yStride, cStride, aStride int) error {
	_ = "STUB: not implemented"
	// Copy planes
	return nil
}

// It's the developer's responsibility to handle frame's writability
func (d *FrameData) FromImage(src image.Image) error {
	_ = "STUB: not implemented"
	// Copy planes
	return nil
}

var _ frameDataFramer = (*frameDataFrame)(nil)

type frameDataFrame struct {
	f *Frame
}

func newFrameDataFrame(f *Frame) *frameDataFrame { _ = "STUB: not implemented"; return nil }

func (f *frameDataFrame) bytes(align int) ([]byte, error) {
	_ = "STUB: not implemented"
	// Get funcs
	return nil, nil
}

// Get buffer size

// Invalid buffer size

// Create buffer

// Copy to buffer

func (f *frameDataFrame) copyPlanes(ps []frameDataPlane) error {
	_ = "STUB: not implemented"
	// Check writability
	return nil
}

// Prepare data

// Convert data

// Convert linesize

// Copy data

func (f *frameDataFrame) height() int { _ = "STUB: not implemented"; return 0 }

func (f *frameDataFrame) mediaType() MediaType {
	_ = "STUB: not implemented"

	// Audio
	return *new(MediaType)
}

// Video

func (f *frameDataFrame) pixelFormat() PixelFormat {
	_ = "STUB: not implemented"
	return *new(PixelFormat)
}

func (f *frameDataFrame) planes(b []byte, align int) ([]frameDataPlane, error) {
	_ = "STUB: not implemented"
	// Get line and plane sizes
	return nil, nil
}

// Get buffer size

// Update line and plane sizes

// Below is mostly inspired by https://ffmpeg.org/doxygen/7.0/group__lavu__picture.html#ga24a67963c3ae0054a2a4bab35930e694

// Get linesize

// Align linesize

// Get plane sizes

// Update line and plane sizes

// Loop through plane sizes

// Get end

// Append plane

// Update start

func (f *frameDataFrame) width() int { _ = "STUB: not implemented"; return 0 }
