package colorful

import "math"

// Source: https://github.com/hsluv/hsluv-go
// Under MIT License
// Modified so that Saturation and Luminance are in [0..1] instead of [0..100].

func LuvLChToHSLuv(l, c, h float64) (float64, float64, float64) {
	if c <= achromaticLCh {
		return 0, 0, clamp01(l)
	}

	// [-1..1] but the code expects it to be [-100..100]
	c *= 100.0
	l *= 100.0

	var s, max float64
	if l > 99.9999999 || l < 0.00000001 {
		s = 0.0
	} else {
		max = maxChromaForLH(l, h)
		s = c / max * 100.0
	}
	return h, clamp01(s / 100.0), clamp01(l / 100.0)
}

func HSLuvToLuvLCh(h, s, l float64) (float64, float64, float64) {
	l *= 100.0
	s *= 100.0

	var c, max float64
	if l > 99.9999999 || l < 0.00000001 {
		c = 0.0
	} else {
		max = maxChromaForLH(l, h)
		c = max / 100.0 * s
	}

	// c is [-100..100], but for LCh it's supposed to be almost [-1..1]
	return clamp01(l / 100.0), c / 100.0, h
}

func LuvLChToHPLuv(l, c, h float64) (float64, float64, float64) {
	if c <= achromaticLCh {
		return 0, 0, l
	}

	// [-1..1] but the code expects it to be [-100..100]
	c *= 100.0
	l *= 100.0

	var s, max float64
	if l > 99.9999999 || l < 0.00000001 {
		s = 0.0
	} else {
		max = maxSafeChromaForL(l)
		s = c / max * 100.0
	}
	return h, s / 100.0, l / 100.0
}

func HPLuvToLuvLCh(h, s, l float64) (float64, float64, float64) {
	// [-1..1] but the code expects it to be [-100..100]
	l *= 100.0
	s *= 100.0

	var c, max float64
	if l > 99.9999999 || l < 0.00000001 {
		c = 0.0
	} else {
		max = maxSafeChromaForL(l)
		c = max / 100.0 * s
	}
	return l / 100.0, c / 100.0, h
}

// HSLuv creates a new Color from values in the HSLuv color space.
// Hue in [0..360], a Saturation [0..1], and a Luminance (lightness) in [0..1].
//
// The returned color values are clamped (using .Clamped), so this will never output
// an invalid color.
func HSLuv(h, s, l float64) Color {
	// HSLuv -> LuvLCh -> CIELUV -> CIEXYZ -> Linear RGB -> sRGB
	l, u, v := LuvLChToLuv(HSLuvToLuvLCh(h, s, l))
	return LinearRgb(XyzToLinearRgb(LuvToXyzWhiteRef(l, u, v, D65))).Clamped()
}

// HPLuv creates a new Color from values in the HPLuv color space.
// Hue in [0..360], a Saturation [0..1], and a Luminance (lightness) in [0..1].
//
// The returned color values are clamped (using .Clamped), so this will never output
// an invalid color.
func HPLuv(h, s, l float64) Color {
	// HPLuv -> LuvLCh -> CIELUV -> CIEXYZ -> Linear RGB -> sRGB
	l, u, v := LuvLChToLuv(HPLuvToLuvLCh(h, s, l))
	return LinearRgb(XyzToLinearRgb(LuvToXyzWhiteRef(l, u, v, D65))).Clamped()
}

// HSLuv returns the Hue, Saturation and Luminance of the color in the HSLuv
// color space. Hue in [0..360], a Saturation [0..1], and a Luminance
// (lightness) in [0..1].
func (col Color) HSLuv() (h, s, l float64) {
	// sRGB -> Linear RGB -> CIEXYZ -> CIELUV -> LuvLCh -> HSLuv
	return LuvLChToHSLuv(col.LuvLChWhiteRef(D65))
}

// HPLuv returns the Hue, Saturation and Luminance of the color in the HPLuv
// color space. Hue in [0..360], a Saturation [0..1], and a Luminance
// (lightness) in [0..1].
//
// Note that HPLuv can only represent pastel colors, and so the Saturation
// value could be much larger than 1 for colors it can't represent.
func (col Color) HPLuv() (h, s, l float64) {
	return LuvLChToHPLuv(col.LuvLChWhiteRef(D65))
}

// hslDistance is the distance that DistanceHSLuv and DistanceHPLuv document.
func hslDistance(h1, s1, l1, h2, s2, l2 float64) float64 {
	deltaH := math.Abs(h1 - h2)
	deltaH = math.Min(deltaH, 360.0-deltaH) // The shorter way around.
	// HPLuv saturations can be far above 1.
	weight := math.Min(s1*s2, 1.0)
	return math.Sqrt(weight*sq(deltaH/100.0) + sq(s1-s2) + sq(l1-l2))
}

// DistanceHSLuv calculates a distance in the HSLuv colorspace, similar to the
// Euclidean distance. This is not a standard metric. For how different colors
// look, use DistanceCIEDE2000 or DistanceLuv.
//
// The Hue difference is divided by 100, so that H, S, and L have similar ranges.
// It is also multiplied by the geometric mean of the Saturations, because hue
// matters less the closer colors are to gray.
func (c1 Color) DistanceHSLuv(c2 Color) float64 {
	h1, s1, l1 := c1.HSLuv()
	h2, s2, l2 := c2.HSLuv()
	return hslDistance(h1, s1, l1, h2, s2, l2)
}

// DistanceHPLuv calculates a distance in the HPLuv colorspace, in the same way
// as DistanceHSLuv. The factor for the Saturations is at most 1, since they can
// be much larger than that in HPLuv.
func (c1 Color) DistanceHPLuv(c2 Color) float64 {
	h1, s1, l1 := c1.HPLuv()
	h2, s2, l2 := c2.HPLuv()
	return hslDistance(h1, s1, l1, h2, s2, l2)
}

func maxChromaForLH(l, h float64) float64 {
	hRad := h / 360.0 * math.Pi * 2.0
	minLength := math.MaxFloat64
	for _, line := range getBounds(l) {
		length := lengthOfRayUntilIntersect(hRad, line[0], line[1])
		if length > 0.0 && length < minLength {
			minLength = length
		}
	}
	return minLength
}

// getBounds returns the lines, as slope and intercept in the (u, v) plane, that
// bound the sRGB gamut at lightness l, which is in [0..100]. There are two for
// each of R, G and B: where the linear component is 0 and where it is 1.
//
// With un and vn of the D65 white, and U = u/(13*l) + un and V = v/(13*l) + vn,
// CIELUV gives X = Y*9*U/(4*V) and Z = Y*(12 - 3*U - 20*V)/(4*V). The lines are
// the solution for v of m[0]*X + m[1]*Y + m[2]*Z = limit, where m is a row of
// xyzToLinearRgb. This is the derivation of the HSLuv reference,
// https://github.com/hsluv/hsluv/blob/main/math/hsluv.mac
func getBounds(l float64) [6][2]float64 {
	var ret [6][2]float64
	y := cub((l + 16.0) / 116.0)
	if y <= epsilon {
		y = l / kappa
	}
	un, vn := xyz_to_uv(D65[0], D65[1], D65[2])
	for i, m := range xyzToLinearRgb {
		for k := 0; k < 2; k++ {
			limit := float64(k)
			slope := (9.0*m[0] - 3.0*m[2]) * y
			intercept := 13.0 * l * ((9.0*un*m[0]+4.0*vn*m[1]+(12.0-3.0*un-20.0*vn)*m[2])*y - 4.0*vn*limit)
			divisor := (20.0*m[2]-4.0*m[1])*y + 4.0*limit
			ret[i*2+k] = [2]float64{slope / divisor, intercept / divisor}
		}
	}
	return ret
}

func lengthOfRayUntilIntersect(theta, x, y float64) (length float64) {
	length = y / (math.Sin(theta) - x*math.Cos(theta))
	return
}

func maxSafeChromaForL(l float64) float64 {
	minLength := math.MaxFloat64
	for _, line := range getBounds(l) {
		m1 := line[0]
		b1 := line[1]
		x := intersectLineLine(m1, b1, -1.0/m1, 0.0)
		dist := distanceFromPole(x, b1+x*m1)
		if dist < minLength {
			minLength = dist
		}
	}
	return minLength
}

func intersectLineLine(x1, y1, x2, y2 float64) float64 {
	return (y1 - y2) / (x2 - x1)
}

func distanceFromPole(x, y float64) float64 {
	return math.Sqrt(math.Pow(x, 2.0) + math.Pow(y, 2.0))
}
