package astiav

// https://ffmpeg.org/doxygen/8.0/group__lavc__packet__side__data.html#gga9a80bfcacc586b483a973272800edb97a2093332d8086d25a04942ede61007f6a
// https://ffmpeg.org/doxygen/8.0/group__lavu__frame.html#ggae01fa7e427274293aacdf2adc17076bca6b0b1ee4315f322922710f65d02a146b
type SkipSamples struct {
	ReasonEnd   uint8
	ReasonStart uint8
	SkipEnd     uint32
	SkipStart   uint32
}

func newSkipSamplesFromBytes(b []byte) (*SkipSamples, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ss *SkipSamples) bytes() (b []byte) { _ = "STUB: not implemented"; return nil }
