// Okhsl and Okhsv are ported from Björn Ottosson's reference code in
// https://bottosson.github.io/posts/colorpicker/ and
// https://bottosson.github.io/posts/gamutclipping/, under this license:
//
// Copyright (c) 2021 Björn Ottosson
//
// Permission is hereby granted, free of charge, to any person obtaining a copy of
// this software and associated documentation files (the "Software"), to deal in
// the Software without restriction, including without limitation the rights to
// use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies
// of the Software, and to permit persons to whom the Software is furnished to do
// so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package colorful

import "math"

// Okhsl and Okhsv scale OkLab chroma so that saturation 1 is the edge of the
// sRGB gamut, which takes finding that edge for each hue. The reference code
// finds it approximately, and this port differs from it to find it exactly:
//
//   - It uses this package's CSS Color 4 OkLab matrices, so Okhsl agrees with
//     Color.OkLab and grays have zero chroma. The reference code has its own
//     matrices, rounded to 10 digits.
//   - It refines both gamut edges with Halley's method until the steps stop
//     changing the result. The reference code takes one step, which it says
//     gives an error below 1e-6 except for some blue hues, and suggests two
//     or three steps for more accuracy. Next to the blue primary, around
//     263.9°, the initial estimate is poor enough that even three are not.
//   - For the upper edge, each step refines for the RGB channel that is
//     currently highest. The reference code takes the smallest of the three
//     channels' steps, which stops short of the edge where a channel nears 1
//     without reaching it, as green does around the yellow primary: at hue
//     101.2° and lightness 0.94, three such steps give a chroma 0.003 short.
//   - It uses -0.14503204 for k4 in the green branch of computeMaxSaturation,
//     where the reference code has +0.14503204. ColorAide, which includes
//     Ottosson's fitting notebook in tools/oklab_srgb_gamut_approximation.py
//     and reran it with full-precision matrices, has the minus sign, which
//     improves the initial guess for green hues from a typical error of 0.09 to
//     0.0014. The result is the same either way, since the refinement converges.
//
// Like the reference code, it takes the lower edge to be where the channel
// picked by computeMaxSaturation reaches 0. Next to the blue primary, between
// hues 264.05° and 264.21°, red dips just below 0 and back before green
// reaches 0. Taking the edge where green reaches 0 keeps the primary at
// saturation 1, but colors in the dip are slightly outside the gamut, with red
// down to about -0.007, even at saturations below 1.
const (
	// halleyTolerance is the step, relative to the result, below which
	// Halley's method has converged: the error after it is about its cube.
	halleyTolerance = 1e-12
	// maxHalleySteps bounds the refinement in case it fails to converge.
	maxHalleySteps = 20
)

// lmsToLinearRgb converts the LMS of OkLab to linear sRGB, as lmsToXyz then
// XyzToLinearRgb.
var lmsToLinearRgb = func() (m [3][3]float64) {
	for j := 0; j < 3; j++ {
		m[0][j], m[1][j], m[2][j] = XyzToLinearRgb(lmsToXyz[0][j], lmsToXyz[1][j], lmsToXyz[2][j])
	}
	return
}()

func okLabToLinearRgb(l, a, b float64) (r, g, bl float64) {
	return XyzToLinearRgb(OkLabToXyz(l, a, b))
}

// lmsSlopes returns how fast the cube roots of L, M and S change with chroma
// for the hue (a, b), from the a and b columns of okLabToLms.
func lmsSlopes(a, b float64) [3]float64 {
	return [3]float64{
		okLabToLms[0][1]*a + okLabToLms[0][2]*b,
		okLabToLms[1][1]*a + okLabToLms[1][2]*b,
		okLabToLms[2][1]*a + okLabToLms[2][2]*b,
	}
}

// toe maps OkLab lightness to Okhsl lightness, which is closer to CIE L*.
// toeInv is its inverse.
func toe(x float64) float64 {
	const k1 = 0.206
	const k2 = 0.03
	const k3 = (1.0 + k1) / (1.0 + k2)
	return 0.5 * (k3*x - k1 + math.Sqrt((k3*x-k1)*(k3*x-k1)+4*k2*k3*x))
}

func toeInv(x float64) float64 {
	const k1 = 0.206
	const k2 = 0.03
	const k3 = (1.0 + k1) / (1.0 + k2)
	return (x*x + k1*x) / (k3 * (x + k2))
}

// computeMaxSaturation returns the largest saturation S = C/L in the sRGB
// gamut for a hue, where one of the RGB channels reaches 0. Along a line of
// constant S, linear RGB is L³ times its value at L = 1, so this does not
// depend on L. a and b must be normalized so that a*a + b*b == 1.
func computeMaxSaturation(a, b float64) float64 {
	// Pick the channel that reaches 0 and estimate S with a polynomial. Next
	// to the blue primary, red dips just below 0 and back before green reaches
	// 0, and green is the one picked, which keeps the primary at saturation 1.
	var ch int
	var k0, k1, k2, k3, k4 float64
	switch {
	case -1.88170328*a-0.80936493*b > 1:
		ch = 0
		k0, k1, k2, k3, k4 = 1.19086277, 1.76576728, 0.59662641, 0.75515197, 0.56771245
	case 1.81444104*a-1.19445276*b > 1:
		ch = 1
		k0, k1, k2, k3, k4 = 0.73956515, -0.45954404, 0.08285427, 0.12541070, -0.14503204
	default:
		ch = 2
		k0, k1, k2, k3, k4 = 1.35733652, -0.00915799, -1.15130210, -0.50559606, 0.00692167
	}
	S := k0 + k1*a + k2*b + k3*a*a + k4*a*b

	k := lmsSlopes(a, b)
	w := lmsToLinearRgb[ch]
	for i := 0; i < maxHalleySteps; i++ {
		l_ := 1 + S*k[0]
		m_ := 1 + S*k[1]
		s_ := 1 + S*k[2]
		f := w[0]*l_*l_*l_ + w[1]*m_*m_*m_ + w[2]*s_*s_*s_
		f1 := 3 * (w[0]*k[0]*l_*l_ + w[1]*k[1]*m_*m_ + w[2]*k[2]*s_*s_)
		f2 := 6 * (w[0]*k[0]*k[0]*l_ + w[1]*k[1]*k[1]*m_ + w[2]*k[2]*k[2]*s_)
		step := f * f1 / (f1*f1 - 0.5*f*f2)
		S -= step
		if math.Abs(step) <= halleyTolerance*S {
			break
		}
	}
	return S
}

// lc is a point in OkLab by lightness and chroma.
type lc struct {
	L, C float64
}

// st holds the slopes of the gamut triangle's sides: S = C/L for the lower
// side, and T = C/(1-L) for the upper one.
type st struct {
	S, T float64
}

// findCusp returns the point of highest chroma in the sRGB gamut for a hue. a
// and b must be normalized so that a*a + b*b == 1.
func findCusp(a, b float64) lc {
	sCusp := computeMaxSaturation(a, b)

	// Scale lightness so the largest RGB channel is 1.
	k := lmsSlopes(a, b)
	var lms [3]float64
	for i := range lms {
		u := 1 + sCusp*k[i]
		lms[i] = u * u * u
	}
	rgb := mul3(lmsToLinearRgb, lms)
	lCusp := math.Cbrt(1.0 / math.Max(math.Max(rgb[0], rgb[1]), rgb[2]))
	return lc{L: lCusp, C: lCusp * sCusp}
}

// findGamutIntersection returns t such that (L, C) = (L0*(1-t) + t*L1, t*C1)
// lies on the edge of the sRGB gamut. a and b must be normalized so that
// a*a + b*b == 1.
//
// It is exact except just above the cusp of hues between 264.05° and 264.21°,
// next to the blue primary. There red dips just below 0 and back along the
// lower edge, and the upper edge does not account for that.
func findGamutIntersection(a, b, L1, C1, L0 float64, cusp lc) float64 {
	if (L1-L0)*cusp.C-(cusp.L-L0)*C1 <= 0 {
		// The lower edge is the straight line from black to the cusp.
		return cusp.C * L0 / (C1*cusp.L + cusp.C*(L0-L1))
	}

	// The upper edge curves from the cusp to white. Start from the straight
	// line between them, then refine for where the highest RGB channel
	// reaches 1.
	t := cusp.C * (L0 - 1.0) / (C1*(cusp.L-1.0) + cusp.C*(L0-L1))

	k := lmsSlopes(a, b)
	var du [3]float64
	for i := range du {
		du[i] = L1 - L0 + C1*k[i]
	}
	for i := 0; i < maxHalleySteps; i++ {
		L := L0*(1.0-t) + t*L1
		C := t * C1
		var lms, lms1, lms2 [3]float64
		for j := range lms {
			u := L + C*k[j]
			lms[j] = u * u * u
			lms1[j] = 3 * du[j] * u * u
			lms2[j] = 6 * du[j] * du[j] * u
		}
		rgb, rgb1, rgb2 := mul3(lmsToLinearRgb, lms), mul3(lmsToLinearRgb, lms1), mul3(lmsToLinearRgb, lms2)
		ch := 0
		if rgb[1] > rgb[ch] {
			ch = 1
		}
		if rgb[2] > rgb[ch] {
			ch = 2
		}
		f, f1, f2 := rgb[ch]-1, rgb1[ch], rgb2[ch]
		step := f * f1 / (f1*f1 - 0.5*f*f2)
		t -= step
		if math.Abs(step) <= halleyTolerance*t {
			break
		}
	}
	return t
}

func getSTMax(cusp lc) st {
	return st{S: cusp.C / cusp.L, T: cusp.C / (1 - cusp.L)}
}

// getSTMid returns Ottosson's fitted approximation of the slopes that shape
// Okhsl's saturation scale. It is part of Okhsl's definition, not an
// approximation of the gamut.
func getSTMid(a, b float64) st {
	s := 0.11516993 + 1.0/(7.44778970+4.15901240*b+
		a*(-2.19557347+1.75198401*b+
			a*(-2.13704948-10.02301043*b+
				a*(-4.24894561+5.38770819*b+4.69891013*a))))

	t := 0.11239642 + 1.0/(1.61320320-0.68124379*b+
		a*(0.40370612+0.90148123*b+
			a*(-0.27087943+0.61223990*b+
				a*(0.00299215-0.45399568*b-0.14661872*a))))

	return st{S: s, T: t}
}

// getCs returns the chromas that Okhsl's saturations 0, 0.8 and 1 map to,
// roughly: c0, cmid and cmax, the edge of the gamut, for a lightness and hue.
func getCs(L, a, b float64) (c0, cmid, cmax float64) {
	cusp := findCusp(a, b)

	cmax = findGamutIntersection(a, b, L, 1, L, cusp)
	stMax := getSTMax(cusp)

	k := cmax / math.Min(L*stMax.S, (1-L)*stMax.T)

	stMid := getSTMid(a, b)
	ca := L * stMid.S
	cb := (1.0 - L) * stMid.T
	cmid = 0.9 * k * math.Sqrt(math.Sqrt(1.0/(1.0/(ca*ca*ca*ca)+1.0/(cb*cb*cb*cb))))

	ca = L * 0.4
	cb = (1.0 - L) * 0.8
	c0 = math.Sqrt(1.0 / (1.0/(ca*ca) + 1.0/(cb*cb)))
	return
}

// Okhsl returns the Okhsl representation of the color. The hue h is in degrees
// [0..360), the same as OkLch's, and s and l are in [0..1]. Saturation 1 is
// the edge of the sRGB gamut. Grays have hue 0.
//
// Okhsl only covers the sRGB gamut, so call Clamped first if the color might be
// outside it. Otherwise s can be outside [0..1], and converting back can give a
// different color.
func (col Color) Okhsl() (h, s, l float64) {
	L, a, b := col.OkLab()
	C, h := chromaHue(a, b)
	if C <= achromaticOkLCh {
		return 0, 0, toe(L)
	}
	c0, cmid, cmax := getCs(L, a/C, b/C)

	const mid = 0.8
	const midInv = 1.25
	if C < cmid {
		k1 := mid * c0
		k2 := 1.0 - k1/cmid
		t := C / (k1 + k2*C)
		s = t * mid
	} else {
		k0 := cmid
		k1 := (1.0 - mid) * cmid * cmid * midInv * midInv / c0
		k2 := 1.0 - k1/(cmax-cmid)
		t := (C - k0) / (k1 + k2*(C-k0))
		s = mid + (1.0-mid)*t
	}
	return h, s, toe(L)
}

// Okhsl creates a Color from Okhsl coordinates. The hue h is in degrees, and s
// and l are in [0..1]. Lightness at or above 1 gives white, and at or below 0
// black.
func Okhsl(h, s, l float64) Color {
	if l >= 1 {
		return Color{1, 1, 1}
	} else if l <= 0 {
		return Color{0, 0, 0}
	}

	a_ := math.Cos(h * math.Pi / 180)
	b_ := math.Sin(h * math.Pi / 180)
	L := toeInv(l)
	c0, cmid, cmax := getCs(L, a_, b_)

	const mid = 0.8
	const midInv = 1.25
	var C float64
	if s < mid {
		t := midInv * s
		k1 := mid * c0
		k2 := 1.0 - k1/cmid
		C = t * k1 / (1.0 - k2*t)
	} else {
		t := (s - mid) / (1 - mid)
		k0 := cmid
		k1 := (1.0 - mid) * cmid * cmid * midInv * midInv / c0
		k2 := 1.0 - k1/(cmax-cmid)
		C = k0 + t*k1/(1.0-k2*t)
	}
	return OkLab(L, C*a_, C*b_)
}

// Okhsv returns the Okhsv representation of the color. The hue h is in degrees
// [0..360), the same as OkLch's, and s and v are in [0..1]. Grays have hue 0.
//
// Okhsv only covers the sRGB gamut, so call Clamped first if the color might be
// outside it. Otherwise s and v can be outside [0..1].
func (col Color) Okhsv() (h, s, v float64) {
	L, a, b := col.OkLab()
	C, h := chromaHue(a, b)
	if C <= achromaticOkLCh {
		return 0, 0, toe(L)
	}
	a_ := a / C
	b_ := b / C

	stMax := getSTMax(findCusp(a_, b_))
	sMax := stMax.S
	tMax := stMax.T
	const s0 = 0.5
	k := 1 - s0/sMax

	// Find lightness and chroma at value 1 as if the gamut were a triangle.
	t := tMax / (C + L*tMax)
	Lv := t * L
	Cv := t * C

	// Invert the compensation Okhsv(h, s, v) applies for the toe and for the
	// gamut's curved upper edge.
	Lvt := toeInv(Lv)
	Cvt := Cv * Lvt / Lv
	rr, gg, bb := okLabToLinearRgb(Lvt, a_*Cvt, b_*Cvt)
	scaleL := math.Cbrt(1.0 / math.Max(math.Max(rr, gg), math.Max(bb, 0.0)))

	L = L / scaleL
	L = toe(L)

	v = L / Lv
	s = (s0 + tMax) * Cv / (tMax*s0 + tMax*k*Cv)
	return h, s, v
}

// Okhsv creates a Color from Okhsv coordinates. The hue h is in degrees, and s
// and v are in [0..1].
func Okhsv(h, s, v float64) Color {
	a_ := math.Cos(h * math.Pi / 180)
	b_ := math.Sin(h * math.Pi / 180)

	stMax := getSTMax(findCusp(a_, b_))
	sMax := stMax.S
	tMax := stMax.T
	const s0 = 0.5
	k := 1 - s0/sMax

	// Lightness and chroma at value 1, as if the gamut were a triangle.
	Lv := 1 - s*s0/(s0+tMax-tMax*k*s)
	Cv := s * tMax * s0 / (s0 + tMax - tMax*k*s)

	L := v * Lv
	C := v * Cv

	// Compensate for the toe and for the gamut's curved upper edge.
	Lvt := toeInv(Lv)
	Cvt := Cv * Lvt / Lv

	Lnew := toeInv(L)
	if L != 0 {
		C = C * Lnew / L
	}
	L = Lnew

	rr, gg, bb := okLabToLinearRgb(Lvt, a_*Cvt, b_*Cvt)
	scaleL := math.Cbrt(1.0 / math.Max(math.Max(rr, gg), math.Max(bb, 0.0)))

	return OkLab(L*scaleL, C*scaleL*a_, C*scaleL*b_)
}
