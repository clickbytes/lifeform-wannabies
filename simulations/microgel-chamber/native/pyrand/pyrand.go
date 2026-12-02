// Package pyrand reproduces CPython's random.Random(seed) for non-negative
// integer seeds: the MT19937 generator seeded with init_by_array, and the
// 53-bit random() built from two 32-bit outputs.
//
// The sequence equals CPython's bit for bit, so a model ported from Python can
// consume the same draws in the same order.
package pyrand

const (
	n         = 624
	m         = 397
	matrixA   = 0x9908b0df
	upperMask = 0x80000000
	lowerMask = 0x7fffffff
)

// Rand is one generator. It is not safe for concurrent use.
type Rand struct {
	mt    [n]uint32
	index int
}

// New returns the generator that random.Random(seed) creates in CPython.
// The key passed to init_by_array holds the 32-bit little-endian words of the
// seed: one word below 2^32 (including 0), two words otherwise.
func New(seed uint64) *Rand {
	key := []uint32{uint32(seed)}
	if hi := uint32(seed >> 32); hi != 0 {
		key = append(key, hi)
	}
	r := &Rand{}
	r.initByArray(key)
	return r
}

func (r *Rand) initGenrand(s uint32) {
	r.mt[0] = s
	for i := 1; i < n; i++ {
		r.mt[i] = 1812433253*(r.mt[i-1]^(r.mt[i-1]>>30)) + uint32(i)
	}
	r.index = n
}

func (r *Rand) initByArray(key []uint32) {
	r.initGenrand(19650218)
	i, j := 1, 0
	k := n
	if len(key) > k {
		k = len(key)
	}
	for ; k > 0; k-- {
		r.mt[i] = (r.mt[i] ^ ((r.mt[i-1] ^ (r.mt[i-1] >> 30)) * 1664525)) + key[j] + uint32(j)
		i++
		j++
		if i >= n {
			r.mt[0] = r.mt[n-1]
			i = 1
		}
		if j >= len(key) {
			j = 0
		}
	}
	for k = n - 1; k > 0; k-- {
		r.mt[i] = (r.mt[i] ^ ((r.mt[i-1] ^ (r.mt[i-1] >> 30)) * 1566083941)) - uint32(i)
		i++
		if i >= n {
			r.mt[0] = r.mt[n-1]
			i = 1
		}
	}
	r.mt[0] = 0x80000000
}

func (r *Rand) twist() {
	for kk := 0; kk < n; kk++ {
		y := (r.mt[kk] & upperMask) | (r.mt[(kk+1)%n] & lowerMask)
		v := r.mt[(kk+m)%n] ^ (y >> 1)
		if y&1 != 0 {
			v ^= matrixA
		}
		r.mt[kk] = v
	}
	r.index = 0
}

// Uint32 returns the next tempered 32-bit output (genrand_uint32).
func (r *Rand) Uint32() uint32 {
	if r.index >= n {
		r.twist()
	}
	y := r.mt[r.index]
	r.index++
	y ^= y >> 11
	y ^= (y << 7) & 0x9d2c5680
	y ^= (y << 15) & 0xefc60000
	y ^= y >> 18
	return y
}

// Random is random.random(): a float in [0, 1) with 53 random bits, taken
// from two 32-bit outputs.
func (r *Rand) Random() float64 {
	a := r.Uint32() >> 5
	b := r.Uint32() >> 6
	// a*2^26+b is below 2^53, so the sum and the division are exact.
	return float64(uint64(a)<<26|uint64(b)) / 9007199254740992.0
}

// Uniform is random.uniform(a, b) = a + (b-a)*random(). The explicit
// conversion keeps the product from fusing with the sum on any architecture.
func (r *Rand) Uniform(a, b float64) float64 {
	return a + float64((b-a)*r.Random())
}

// Clone returns an independent generator in the same state.
func (r *Rand) Clone() *Rand {
	c := *r
	return &c
}
