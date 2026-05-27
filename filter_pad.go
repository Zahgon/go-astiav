package astiav

// Struct attributes are internal but there are C functions to get some of them
type FilterPad struct {
	mediaType MediaType
}

func newFilterPad(mediaType MediaType) *FilterPad { _ = "STUB: not implemented"; return nil }

func (fp *FilterPad) MediaType() MediaType { _ = "STUB: not implemented"; return *new(MediaType) }
