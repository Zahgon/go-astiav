package astiav

//#include "atomic.h"
//#include "io_interrupter.h"
//#include <libavutil/mem.h>
//#include <stdlib.h>
import "C"

type IOInterrupter struct {
	c *C.AVIOInterruptCB
	i C.atomic_int
}

func NewIOInterrupter() *IOInterrupter { _ = "STUB: not implemented"; return nil }

func (i *IOInterrupter) Free() { _ = "STUB: not implemented"; return }

func (i *IOInterrupter) Interrupt() { _ = "STUB: not implemented"; return }

func (i *IOInterrupter) Interrupted() bool { _ = "STUB: not implemented"; return false }

func (i *IOInterrupter) Resume() { _ = "STUB: not implemented"; return }
