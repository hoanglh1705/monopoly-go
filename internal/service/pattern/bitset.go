package pattern

import "math/bits"

type Bitset []uint64

func NewBitset(size int) Bitset {
	return make([]uint64, (size+63)/64)
}

func (b Bitset) Set(i int) {
	b[i>>6] |= 1 << (uint(i) & 63)
}

func (b Bitset) AndWith(o Bitset) {
	for i := range b {
		b[i] &= o[i]
	}
}

func (b Bitset) Clone() Bitset {
	out := make([]uint64, len(b))
	copy(out, b)
	return out
}

func (b Bitset) ForEachSetBit(fn func(id int)) {
	for wi, w := range b {
		for w != 0 {
			tz := bits.TrailingZeros64(w)
			id := wi*64 + tz
			fn(id)
			w &= w - 1
		}
	}
}

func AllOnes(n int) Bitset {
	b := NewBitset(n)
	for i := range b {
		b[i] = ^uint64(0)
	}

	if rem := n % 64; rem != 0 {
		b[len(b)-1] &= (uint64(1) << uint(rem)) - 1
	}
	return b
}
