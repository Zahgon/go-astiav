package astiav

//#include <libavutil/dict.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVDictionaryEntry.html
type DictionaryEntry struct {
	c *C.AVDictionaryEntry
}

func newDictionaryEntryFromC(c *C.AVDictionaryEntry) *DictionaryEntry {
	_ = "STUB: not implemented"
	return nil
}

// https://ffmpeg.org/doxygen/8.0/structAVDictionaryEntry.html#a38fc80176f8f839282bb61c03392e194
func (e DictionaryEntry) Key() string { _ = "STUB: not implemented"; return "" }

// https://ffmpeg.org/doxygen/8.0/structAVDictionaryEntry.html#aa38678f2cad36f120d42e56449c5edb4
func (e DictionaryEntry) Value() string { _ = "STUB: not implemented"; return "" }
