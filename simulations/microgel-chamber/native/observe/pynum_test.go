package observe

import (
	"math"
	"testing"
)

// Values computed by statistics.mean on Python 3.14.7, as IEEE 754 bit patterns.
var pythonMeans = []struct {
	values []uint64
	mean   uint64
}{
	{[]uint64{0x3fe7cff238494670}, 0x3fe7cff238494670},
	{[]uint64{0x3f73ce9f8c7d6103, 0xbfbb071d67583980}, 0xbfa9ca336e906370},
	{[]uint64{0xbfda2f04616563d8, 0x3fd3ffd27f27c2be, 0xc01d51546738bd6c}, 0xc003cd8503930fa9},
	{[]uint64{0xc04eb0f1493897c4, 0xbfdaba39de66f278, 0xc0054bf3554340f0, 0xc0443fa972846b9f, 0xbfb3fda1b77ee198, 0xc086264b9397472e, 0x3fe38fbd3e3aed59}, 0xc05d0b1764273c48},
	{[]uint64{0x3fe4bf586bf31b79, 0x3f83243be33a3ab5, 0x3f4677b17a3b3e4a, 0xc0237aa4d7722460, 0x3f42531865b93525, 0xbf76790e63f08784, 0xbf81a2f61060c29a, 0x3f30c4ffb7080dbf, 0x3fff81455dc01a50, 0xbfee6d29dd5fd6de}, 0xbfe9d80563360a95},
	{[]uint64{0xbf4a3972959da9c7, 0xc003d41978f4c9f9, 0x4074a7feb72ac1d9, 0xbfdabfc435151ece, 0xc079acf020da7cd9, 0x407f7e9bb1d993bf, 0x3fb398b54fb1a4f0, 0xc0389124db92b5f6, 0x3ffcf64aa7fcf792, 0x3fb67ca8e23e20cf, 0x3fd522605afee1ba, 0xbf788fc4b976b4f3, 0x404634a4616560b1, 0xbf31ef81143c75ee, 0x3f52ee037cdfe5cd, 0xc00d8f496053050e, 0xbf2929ba9c998690, 0xc05038cafe804944, 0x3ff3da0979efa888, 0xbf9b655c03003f14, 0xbf642f05ab22886c, 0x3fa48ab099dff11a, 0x3f7f14e269b32f79, 0x4086d7e10d5097a2, 0x3f4f88883a8143ca, 0x3f7011bb7d4dc958, 0x3f947a93d4f9561a, 0xbfe5800f8c679293, 0xbf049e1cadd22073, 0x3f4cbfa63c52aed6, 0xc01c8a7379d98d84, 0xbf4e9e3a81803497, 0x3f82a4f9d1e8832c}, 0x4040a5c694216904},
}

func TestMeanBitsMatchPython(t *testing.T) {
	for i, row := range pythonMeans {
		values := make([]float64, len(row.values))
		for j, bits := range row.values {
			values[j] = math.Float64frombits(bits)
		}
		if got := pyMean(values); math.Float64bits(got) != row.mean {
			t.Errorf("row %d: got %v, Python %v", i, got, math.Float64frombits(row.mean))
		}
	}
}

func TestMeanIsExactWhereARunningSumIsNot(t *testing.T) {
	// A running sum loses the 1.0 and returns 0.
	if got, want := pyMean([]float64{1e100, 1.0, -1e100}), 1.0/3.0; got != want {
		t.Errorf("mean = %v, want %v", got, want)
	}
	// A running sum gives 0.30000000000000004 / 3 = 0.10000000000000002.
	if got := pyMean([]float64{0.1, 0.1, 0.1}); got != 0.1 {
		t.Errorf("mean of three 0.1 = %v, want 0.1", got)
	}
	if got := pyMean([]float64{math.MaxFloat64, math.MaxFloat64}); got != math.MaxFloat64 {
		t.Errorf("mean of two largest floats = %v", got)
	}
	if got := pyMean([]float64{5e-324, 5e-324, 1.5}); got != 0.5 {
		t.Errorf("mean with subnormals = %v, want 0.5", got)
	}
	if got := pyMean([]float64{math.Copysign(0, -1), math.Copysign(0, -1)}); got != 0 || math.Signbit(got) {
		t.Errorf("mean of negative zeros = %v, want +0.0", got)
	}
	if got := pyMean([]float64{1, math.Inf(1)}); !math.IsInf(got, 1) {
		t.Errorf("mean with +Inf = %v", got)
	}
	if got := pyMean([]float64{math.Inf(-1), math.Inf(1)}); !math.IsNaN(got) {
		t.Errorf("mean of opposite infinities = %v, want NaN", got)
	}
	if got := pyMean([]float64{1, math.NaN()}); !math.IsNaN(got) {
		t.Errorf("mean with NaN = %v", got)
	}
}

func TestSumIsCompensatedLikePython(t *testing.T) {
	sum := func(values ...float64) float64 {
		var s pySum
		for _, v := range values {
			s.add(v)
		}
		return s.value()
	}
	// Python 3.12 and later: sum([0.1] * 10) == 1.0 and sum([1e100, 1.0, -1e100]) == 1.0.
	if got := sum(0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1); got != 1.0 {
		t.Errorf("ten times 0.1 = %v, want 1.0", got)
	}
	if got := sum(1e100, 1.0, -1e100); got != 1.0 {
		t.Errorf("sum = %v, want 1.0", got)
	}
	if got := sum(2.8); got != 2.8 {
		t.Errorf("single value = %v", got)
	}
	if got := sum(math.MaxFloat64, math.MaxFloat64); !math.IsInf(got, 1) {
		t.Errorf("overflowed sum = %v, want +Inf", got)
	}
}

func TestReprMatchesPython(t *testing.T) {
	cases := map[float64]string{
		22:                   "22.0",
		40:                   "40.0",
		7.3:                  "7.3",
		8:                    "8.0",
		0:                    "0.0",
		-1.5:                 "-1.5",
		1e16:                 "1e+16",
		1e-5:                 "1e-05",
		1.5e-4:               "0.00015",
		123456789012345:      "123456789012345.0",
		1e15:                 "1000000000000000.0",
		9999999999999998:     "9999999999999998.0",
		math.Inf(1):          "inf",
		math.Inf(-1):         "-inf",
		math.Copysign(0, -1): "-0.0",
	}
	for v, want := range cases {
		if got := pyRepr(v); got != want {
			t.Errorf("repr(%v) = %q, want %q", v, got, want)
		}
	}
	if got := pyRepr(math.NaN()); got != "nan" {
		t.Errorf("repr(nan) = %q", got)
	}
}

func TestParseSizeTable(t *testing.T) {
	table, err := parseSizeTable("ph\tmean_size_um\ttemperature_c\r\n8.0\t6.5\t30\r\n\r\n7.7\t2.8\t30\r\n8.0\t6.0\t30\r\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(table) != 2 || table[SizeKey{30, 8.0}] != 6.0 || table[SizeKey{30, 7.7}] != 2.8 {
		t.Errorf("table = %v", table)
	}
	for _, text := range []string{"", "temperature_c\tph\n30\t8\n", "temperature_c\tph\tmean_size_um\n30\tx\t1\n", "temperature_c\tph\tmean_size_um\n30\t8\n"} {
		if _, err := parseSizeTable(text); err == nil {
			t.Errorf("no error for %q", text)
		}
	}
}
