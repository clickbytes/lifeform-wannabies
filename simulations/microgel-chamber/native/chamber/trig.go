package chamber

import "math"

// sin and cos follow the Go standard library's math.Sin and math.Cos (the
// Cephes kernels in $GOROOT/src/math/sin.go, BSD-style licence of the Go
// authors) operation by operation. The standard functions are compiled with
// fused multiply-add on arm64 and on amd64 at GOAMD64=v3, which changes their
// last bit and, through particle positions and the local water, the run. Here
// every product is rounded on its own, so one seed gives one run on every
// architecture. On the default amd64 build the results equal math.Sin and
// math.Cos bit for bit, which trig_test.go checks.

const (
	pi4A = 7.85398125648498535156e-1  // Pi/4 split into three parts
	pi4B = 3.77489470793079817668e-8  //
	pi4C = 2.69515142907905952645e-15 //
	// trigDirect is the largest argument reduced by the three-part subtraction.
	trigDirect = 1 << 29
)

var sinCoefficients = [...]float64{
	1.58962301576546568060e-10,
	-2.50507477628578072866e-8,
	2.75573136213857245213e-6,
	-1.98412698295895385996e-4,
	8.33333333332211858878e-3,
	-1.66666666666666307295e-1,
}

var cosCoefficients = [...]float64{
	-1.13585365213876817300e-11,
	2.08757008419747316778e-9,
	-2.75573141792967388112e-7,
	2.48015872888517045348e-5,
	-1.38888888888730564116e-3,
	4.16666666666665929218e-2,
}

// octant reduces a non-negative argument below trigDirect to j, the octant
// modulo 2 Pi with odd octants moved up, and z, the remainder in [-Pi/4, Pi/4].
func octant(x float64) (j uint64, z float64) {
	j = uint64(x * (4 / math.Pi))
	y := float64(j)
	if j&1 == 1 {
		j++
		y++
	}
	j &= 7
	z = x - float64(y*pi4A)
	z -= float64(y * pi4B)
	z -= float64(y * pi4C)
	return j, z
}

func sinKernel(z, zz float64) float64 {
	p := sinPoly(zz)
	return z + float64(float64(z*zz)*p)
}

func cosKernel(zz float64) float64 {
	q := cosPoly(zz)
	return float64(1.0-float64(0.5*zz)) + float64(float64(zz*zz)*q)
}

// sinPoly is (((((s0*zz)+s1)*zz+s2)*zz+s3)*zz+s4)*zz+s5.
func sinPoly(zz float64) float64 { return poly(&sinCoefficients, zz) }

// cosPoly is the same form with the cosine coefficients.
func cosPoly(zz float64) float64 { return poly(&cosCoefficients, zz) }

func poly(c *[6]float64, zz float64) float64 {
	p := float64(c[0] * zz)
	for i := 1; i < 5; i++ {
		p = float64((p + c[i]) * zz)
	}
	return p + c[5]
}

func sin(x float64) float64 {
	if x == 0 || math.IsNaN(x) || math.IsInf(x, 0) || math.Abs(x) >= trigDirect {
		return math.Sin(x)
	}
	sign := false
	if x < 0 {
		x, sign = -x, true
	}
	j, z := octant(x)
	if j > 3 {
		sign = !sign
		j -= 4
	}
	zz := float64(z * z)
	var y float64
	if j == 1 || j == 2 {
		y = cosKernel(zz)
	} else {
		y = sinKernel(z, zz)
	}
	if sign {
		y = -y
	}
	return y
}

func cos(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) || math.Abs(x) >= trigDirect {
		return math.Cos(x)
	}
	sign := false
	j, z := octant(math.Abs(x))
	if j > 3 {
		j -= 4
		sign = !sign
	}
	if j > 1 {
		sign = !sign
	}
	zz := float64(z * z)
	var y float64
	if j == 1 || j == 2 {
		y = sinKernel(z, zz)
	} else {
		y = cosKernel(zz)
	}
	if sign {
		y = -y
	}
	return y
}
