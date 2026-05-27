package astiav

//#include <libavutil/frame.h>
//#include "frame_side_data.h"
import "C"
import (
	"math"
)

// https://ffmpeg.org/doxygen/8.0/structAVFrameSideData.html
// https://ffmpeg.org/doxygen/8.0/group__lavu__frame.html#gae01fa7e427274293aacdf2adc17076bc
type FrameSideData struct {
	sd   ***C.AVFrameSideData
	size *C.int
}

func newFrameSideDataFromC(sd ***C.AVFrameSideData, size *C.int) *FrameSideData {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/group__lavu__frame.html#ggae01fa7e427274293aacdf2adc17076bcaf525ec92d2c5a78d44950bc3f29972aa
func (d *FrameSideData) RegionsOfInterest() *frameSideDataRegionsOfInterest {
	_ = "STUB: not implemented"
	return nil
}

type frameSideDataRegionsOfInterest struct {
	d *FrameSideData
}

func newFrameSideDataRegionsOfInterest(d *FrameSideData) *frameSideDataRegionsOfInterest {
	_ = "STUB: not implemented"
	return nil
}

func (d *frameSideDataRegionsOfInterest) data(sd *C.AVFrameSideData) *[(math.MaxInt32 - 1) / C.sizeof_AVRegionOfInterest]C.AVRegionOfInterest {
	_ = "STUB: not implemented"
	return nil
}

func (d *frameSideDataRegionsOfInterest) Add(rois []RegionOfInterest) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *frameSideDataRegionsOfInterest) Get() ([]RegionOfInterest, bool) {
	_ = "STUB: not implemented"
	return nil, false
}
