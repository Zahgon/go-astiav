package astiav

//#include <libavutil/rational.h>
import "C"

// https://ffmpeg.org/doxygen/8.0/structAVRational.html
type Rational struct {
	c C.AVRational
}

func newRationalFromC(c C.AVRational) Rational { _ = "STUB: not implemented"; return *new(Rational) }

func NewRational(num, den int) Rational { _ = "STUB: not implemented"; return *new(Rational) }

func (r Rational) Num() int { _ = "STUB: not implemented"; return 0 }

func (r *Rational) SetNum(num int) { _ = "STUB: not implemented"; return }

func (r Rational) Den() int { _ = "STUB: not implemented"; return 0 }

func (r *Rational) SetDen(den int) { _ = "STUB: not implemented"; return }

func (r Rational) Float64() float64 { _ = "STUB: not implemented"; return 0 }

func (r Rational) String() string { _ = "STUB: not implemented"; return "" }

func (r Rational) Invert() Rational { _ = "STUB: not implemented"; return *new(Rational) }

// https://ffmpeg.org/doxygen/8.0/group__lavu__math__rational.html#ga2eb3a275aabacd8421f140a12bab4a91
func (r Rational) Add(v Rational) Rational { _ = "STUB: not implemented"; return *new(Rational) }

// https://ffmpeg.org/doxygen/8.0/group__lavu__math__rational.html#gac66c6198ce5e8a8caf88dfc20782fa59
func (r Rational) Sub(v Rational) Rational { _ = "STUB: not implemented"; return *new(Rational) }

// https://ffmpeg.org/doxygen/8.0/group__lavu__math__rational.html#ga3f9c69432582e2857147bcba3c75dc32
func (r Rational) Mul(v Rational) Rational { _ = "STUB: not implemented"; return *new(Rational) }

// https://ffmpeg.org/doxygen/8.0/group__lavu__math__rational.html#gaffa24e7bd38e12dbac540d8b66461f97
func (r Rational) Div(v Rational) Rational { _ = "STUB: not implemented"; return *new(Rational) }
