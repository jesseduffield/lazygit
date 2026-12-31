// The colorful package provides all kinds of functions for working with colors.
package colorful

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
)

// A color is stored internally using sRGB (standard RGB) values in the range 0-1
type Color struct {
	R, G, B float64
}

// Implement the Go color.Color interface. Components outside [0..1] are
// clamped first.
func (col Color) RGBA() (r, g, b, a uint32) {
	r = uint32(clamp01(col.R)*65535.0 + 0.5)
	g = uint32(clamp01(col.G)*65535.0 + 0.5)
	b = uint32(clamp01(col.B)*65535.0 + 0.5)
	a = 0xFFFF
	return
}

// Constructs a colorful.Color from something implementing color.Color
func MakeColor(col color.Color) (Color, bool) {
	r, g, b, a := col.RGBA()
	if a == 0 {
		return Color{0, 0, 0}, false
	}

	// Since color.Color is alpha pre-multiplied, we need to divide the
	// RGB values by alpha again in order to get back the original RGB.
	alpha := float64(a)
	return Color{float64(r) / alpha, float64(g) / alpha, float64(b) / alpha}, true
}

// RGB255 returns the color as 8-bit components. Components outside [0..1] are
// clamped first.
func (col Color) RGB255() (r, g, b uint8) {
	r = uint8(clamp01(col.R)*255.0 + 0.5)
	g = uint8(clamp01(col.G)*255.0 + 0.5)
	b = uint8(clamp01(col.B)*255.0 + 0.5)
	return
}

// Used to simplify HSLuv testing.
func (col Color) values() (float64, float64, float64) {
	return col.R, col.G, col.B
}

// This is the per-channel tolerance used when comparing colors using AlmostEqualRgb.
const Delta = 1.0 / 255.0

// roundingTolerance generously bounds the floating point rounding error that
// conversions leave in an R, G or B component, which is about 1e-15.
const roundingTolerance = 1e-12

// Hue is undefined for a gray, and a gray that went through rounding or a lower
// precision has a meaningless one. These are the chromas at or below which a
// color counts as gray.
const (
	// achromaticRounding only covers floating point rounding error, about 1e-15.
	// The conversions to HCL, LuvLCh and OkLch use it to keep all precision.
	achromaticRounding = 1e-12
	// achromaticRgb is for max(R, G, B) - min(R, G, B). CSS Color 4 uses this
	// value for the saturation of HSL. It is less than one step of a 16-bit color.
	achromaticRgb = 1e-5
	// achromaticLCh is for HCL and LuvLCh. It is the "powerless hue" epsilon of
	// CSS Color 4 for LCH, where chroma is 100 times larger.
	achromaticLCh = 0.0015 / 100.0
	// achromaticOkLCh is the same for OkLch.
	achromaticOkLCh = 0.000004
)

// chromaHue converts the Cartesian chroma components (a, b) into chroma and a
// hue in degrees in [0..360). Grays get hue 0.
func chromaHue(a, b float64) (c, h float64) {
	c = math.Sqrt(sq(a) + sq(b))
	if c > achromaticRounding {
		h = math.Mod(math.Atan2(b, a)*180/math.Pi+360.0, 360.0)
	}
	return
}

// blendHue interpolates between the hues h1 and h2, in [0..360], of two colors
// with chromas c1 and c2. A gray has no hue, so when exactly one of the colors
// is gray, with a chroma of at most achromatic, the blend keeps the other
// color's hue.
func blendHue(h1, c1, h2, c2, t, achromatic float64) float64 {
	if c1 <= achromatic && c2 > achromatic {
		h1 = h2
	} else if c2 <= achromatic && c1 > achromatic {
		h2 = h1
	}
	return interp_angle(h1, h2, t)
}

// normalizeHue maps any hue in degrees to the equivalent hue in [0..360).
func normalizeHue(h float64) float64 {
	h = math.Mod(h, 360.0)
	if h < 0.0 {
		h += 360.0
		// A tiny negative hue rounds up to exactly 360.
		if h >= 360.0 {
			h = 0.0
		}
	}
	return h
}

// D65 is the default reference white point. It is derived from the chromaticity
// (x=0.3127, y=0.3290) that the sRGB standard specifies, so that sRGB white,
// and every gray, has zero chroma in Lab, Luv and their cylindrical forms.
// This matches CSS Color Level 4.
var D65 = [3]float64{0.3127 / 0.3290, 1.0, (1.0 - 0.3127 - 0.3290) / 0.3290}

// D50 is the reference white of the D50-based color spaces, derived from the
// chromaticity (x=0.3457, y=0.3585) used by CSS Color Level 4.
var D50 = [3]float64{0.3457 / 0.3585, 1.0, (1.0 - 0.3457 - 0.3585) / 0.3585}

// IsValid checks whether the color exists in RGB space, i.e. all values are in
// [0..1]. It allows for floating point rounding error, so values can be outside
// that range by up to 1e-12. Use Clamped if they must be strictly inside it.
func (c Color) IsValid() bool {
	valid := func(v float64) bool {
		return -roundingTolerance <= v && v <= 1.0+roundingTolerance
	}
	return valid(c.R) && valid(c.G) && valid(c.B)
}

// clamp01 clamps from 0 to 1.
func clamp01(v float64) float64 {
	return math.Max(0.0, math.Min(v, 1.0))
}

// Returns Clamps the color into valid range, clamping each value to [0..1]
// If the color is valid already, this is a no-op.
func (c Color) Clamped() Color {
	return Color{clamp01(c.R), clamp01(c.G), clamp01(c.B)}
}

func sq(v float64) float64 {
	return v * v
}

func cub(v float64) float64 {
	return v * v * v
}

// DistanceRgb computes the distance between two colors in RGB space.
// This is not a good measure! Rather do it in Lab space.
func (c1 Color) DistanceRgb(c2 Color) float64 {
	return math.Sqrt(sq(c1.R-c2.R) + sq(c1.G-c2.G) + sq(c1.B-c2.B))
}

// DistanceLinearRgb computes the distance between two colors in linear RGB
// space. This is not useful for measuring how humans perceive color, but
// might be useful for other things, like dithering.
func (c1 Color) DistanceLinearRgb(c2 Color) float64 {
	r1, g1, b1 := c1.LinearRgb()
	r2, g2, b2 := c2.LinearRgb()
	return math.Sqrt(sq(r1-r2) + sq(g1-g2) + sq(b1-b2))
}

// DistanceLinearRGB is deprecated in favour of DistanceLinearRgb.
// They do the exact same thing.
func (c1 Color) DistanceLinearRGB(c2 Color) float64 {
	return c1.DistanceLinearRgb(c2)
}

// DistanceRiemersma is a color distance algorithm developed by Thiadmer Riemersma.
// It uses RGB coordinates, but he claims it has similar results to CIELUV.
// This makes it both fast and accurate.
//
// Sources:
//
//	https://www.compuphase.com/cmetric.htm
//	https://github.com/lucasb-eyer/go-colorful/issues/52
func (c1 Color) DistanceRiemersma(c2 Color) float64 {
	rAvg := (c1.R + c2.R) / 2.0
	// Deltas
	dR := c1.R - c2.R
	dG := c1.G - c2.G
	dB := c1.B - c2.B

	return math.Sqrt((2+rAvg)*dR*dR + 4*dG*dG + (2+(1-rAvg))*dB*dB)
}

// AlmostEqualRgb checks whether each of the R, G and B channels of the two
// colors differs by at most the tolerance Delta (1/255), which is one step of an
// 8-bit color.
func (c1 Color) AlmostEqualRgb(c2 Color) bool {
	const tolerance = Delta + roundingTolerance
	return math.Abs(c1.R-c2.R) <= tolerance &&
		math.Abs(c1.G-c2.G) <= tolerance &&
		math.Abs(c1.B-c2.B) <= tolerance
}

// You don't really want to use this, do you? Go for BlendLab, BlendLuv or BlendHcl.
// t == 0 gives c1 and t == 1 gives c2, up to floating point rounding.
func (c1 Color) BlendRgb(c2 Color, t float64) Color {
	return Color{
		c1.R + t*(c2.R-c1.R),
		c1.G + t*(c2.G-c1.G),
		c1.B + t*(c2.B-c1.B),
	}
}

// Utility used by Hxx color-spaces for interpolating between two angles in [0,360].
// It takes the shorter way around. Between opposite angles, it passes through the
// angles between them, without crossing 0, like CSS Color Level 4.
func interp_angle(a0, a1, t float64) float64 {
	delta := math.Mod(a1-a0, 360.0)
	if delta > 180.0 {
		delta -= 360.0
	} else if delta < -180.0 {
		delta += 360.0
	}
	return math.Mod(a0+t*delta+360.0, 360.0)
}

/// HSV ///
///////////
// From http://en.wikipedia.org/wiki/HSL_and_HSV
// Note that h is in [0..360) and s,v in [0..1]

// Hsv returns the Hue [0..360), Saturation and Value [0..1] of the color.
func (col Color) Hsv() (h, s, v float64) {
	min := math.Min(math.Min(col.R, col.G), col.B)
	v = math.Max(math.Max(col.R, col.G), col.B)
	C := v - min

	// Grays get hue 0, instead of undefined as in wp.
	if C > achromaticRgb {
		s = C / v
		if v == col.R {
			h = math.Mod((col.G-col.B)/C, 6.0)
		}
		if v == col.G {
			h = (col.B-col.R)/C + 2.0
		}
		if v == col.B {
			h = (col.R-col.G)/C + 4.0
		}
		h = normalizeHue(h * 60.0)
	}
	return
}

// Hsv creates a new Color given a Hue in degrees, a Saturation and a Value in [0..1].
// Hues outside [0..360) wrap around.
func Hsv(H, S, V float64) Color {
	Hp := normalizeHue(H) / 60.0
	C := V * S
	X := C * (1.0 - math.Abs(math.Mod(Hp, 2.0)-1.0))

	m := V - C
	r, g, b := 0.0, 0.0, 0.0

	switch {
	case 0.0 <= Hp && Hp < 1.0:
		r = C
		g = X
	case 1.0 <= Hp && Hp < 2.0:
		r = X
		g = C
	case 2.0 <= Hp && Hp < 3.0:
		g = C
		b = X
	case 3.0 <= Hp && Hp < 4.0:
		g = X
		b = C
	case 4.0 <= Hp && Hp < 5.0:
		r = X
		b = C
	case 5.0 <= Hp && Hp < 6.0:
		r = C
		b = X
	}

	return Color{m + r, m + g, m + b}
}

// You don't really want to use this, do you? Go for BlendLab, BlendLuv or BlendHcl.
// t == 0 gives c1 and t == 1 gives c2, up to floating point rounding.
func (c1 Color) BlendHsv(c2 Color, t float64) Color {
	h1, s1, v1 := c1.Hsv()
	h2, s2, v2 := c2.Hsv()

	// https://github.com/lucasb-eyer/go-colorful/pull/60
	if s1 == 0 && s2 != 0 {
		h1 = h2
	} else if s2 == 0 && s1 != 0 {
		h2 = h1
	}

	// We know that h are both in [0..360]
	return Hsv(interp_angle(h1, h2, t), s1+t*(s2-s1), v1+t*(v2-v1))
}

/// HSL ///
///////////

// Hsl returns the Hue [0..360), Saturation [0..1], and Luminance (lightness) [0..1] of the color.
//
// HSL only covers the sRGB gamut, so call Clamped first if the color might be
// outside it. Otherwise the saturation can be outside [0..1] or even infinite.
func (col Color) Hsl() (h, s, l float64) {
	min := math.Min(math.Min(col.R, col.G), col.B)
	max := math.Max(math.Max(col.R, col.G), col.B)

	l = (max + min) / 2

	if max-min <= achromaticRgb {
		s = 0
		h = 0
	} else {
		if l < 0.5 {
			s = (max - min) / (max + min)
		} else {
			s = (max - min) / (2.0 - max - min)
		}

		if max == col.R {
			h = (col.G - col.B) / (max - min)
		} else if max == col.G {
			h = 2.0 + (col.B-col.R)/(max-min)
		} else {
			h = 4.0 + (col.R-col.G)/(max-min)
		}

		h = normalizeHue(h * 60)
	}

	return
}

// Hsl creates a new Color given a Hue in degrees, a Saturation [0..1], and a Luminance (lightness) in [0..1].
// Hues outside [0..360) wrap around.
func Hsl(h, s, l float64) Color {
	if s == 0 {
		return Color{l, l, l}
	}

	var r, g, b float64
	var t1 float64
	var t2 float64
	var tr float64
	var tg float64
	var tb float64

	if l < 0.5 {
		t1 = l * (1.0 + s)
	} else {
		t1 = l + s - l*s
	}

	t2 = 2*l - t1
	h = normalizeHue(h) / 360
	tr = h + 1.0/3.0
	tg = h
	tb = h - 1.0/3.0

	if tr < 0 {
		tr++
	}
	if tr > 1 {
		tr--
	}
	if tg < 0 {
		tg++
	}
	if tg > 1 {
		tg--
	}
	if tb < 0 {
		tb++
	}
	if tb > 1 {
		tb--
	}

	// Red
	if 6*tr < 1 {
		r = t2 + (t1-t2)*6*tr
	} else if 2*tr < 1 {
		r = t1
	} else if 3*tr < 2 {
		r = t2 + (t1-t2)*(2.0/3.0-tr)*6
	} else {
		r = t2
	}

	// Green
	if 6*tg < 1 {
		g = t2 + (t1-t2)*6*tg
	} else if 2*tg < 1 {
		g = t1
	} else if 3*tg < 2 {
		g = t2 + (t1-t2)*(2.0/3.0-tg)*6
	} else {
		g = t2
	}

	// Blue
	if 6*tb < 1 {
		b = t2 + (t1-t2)*6*tb
	} else if 2*tb < 1 {
		b = t1
	} else if 3*tb < 2 {
		b = t2 + (t1-t2)*(2.0/3.0-tb)*6
	} else {
		b = t2
	}

	return Color{r, g, b}
}

/// Hex ///
///////////

// Hex returns the hex "html" representation of the color, as in #ff0080.
// Components outside [0..1] are clamped first.
func (col Color) Hex() string {
	r, g, b := col.RGB255()
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

// Hex parses a "html" hex color-string, either in the 3 "#f0c" or 6 "#ff1034" digits form.
func Hex(scol string) (Color, error) {
	if scol == "" || scol[0] != '#' {
		return Color{}, fmt.Errorf("color: %v is not a hex-color", scol)
	}
	var c Color
	var err error
	switch len(scol) {
	case 4:
		c, err = parseHexColor(scol[1:2], scol[2:3], scol[3:4], 4, 1.0/15.0)
	case 7:
		c, err = parseHexColor(scol[1:3], scol[3:5], scol[5:7], 8, 1.0/255.0)
	default:
		return Color{}, fmt.Errorf("color: %v is not a hex-color", scol)
	}
	if err != nil {
		return Color{}, fmt.Errorf("color: %v is not a hex-color: %w", scol, err)
	}
	return c, nil
}

func parseHexColor(r, g, b string, bits int, factor float64) (Color, error) {
	var c Color
	var v uint64
	var err error

	if v, err = strconv.ParseUint(r, 16, bits); err != nil {
		return Color{}, err
	}
	c.R = float64(v) * factor

	if v, err = strconv.ParseUint(g, 16, bits); err != nil {
		return Color{}, err
	}
	c.G = float64(v) * factor

	if v, err = strconv.ParseUint(b, 16, bits); err != nil {
		return Color{}, err
	}
	c.B = float64(v) * factor

	return c, err
}

/// Linear ///
//////////////
// http://www.sjbrown.co.uk/2004/05/14/gamma-correct-rendering/
// http://www.brucelindbloom.com/Eqn_RGB_to_XYZ.html

// Negative values, from colors outside the gamut, mirror the curve, as in CSS
// Color Level 4.
func linearize(v float64) float64 {
	if v < 0 {
		return -linearize(-v)
	}
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

// LinearRgb converts the color into the linear RGB space (see http://www.sjbrown.co.uk/2004/05/14/gamma-correct-rendering/).
func (col Color) LinearRgb() (r, g, b float64) {
	r = linearize(col.R)
	g = linearize(col.G)
	b = linearize(col.B)
	return
}

// linearize_fast approximates linearize with a polynomial of degree 4 that
// minimizes the largest error, which is 0.024/255. doc/fast_linear_fit.py
// derives the coefficients. Near black, sRGB is linear, so that segment is
// computed exactly.
func linearize_fast(v float64) float64 {
	if v <= 0.04045 {
		return v / 12.92
	}
	x := v - 0.520225
	x2 := x * x
	return (0.23320205210776598 + 0.9722759774792378*x) + x2*((1.1863062729912843+0.2885539561986297*x)+x2*-0.08880737285385383)
}

// FastLinearRgb is much faster than and almost as accurate as LinearRgb.
// BUT it is important to NOTE that they only produce good results for valid colors r,g,b in [0,1].
func (col Color) FastLinearRgb() (r, g, b float64) {
	r = linearize_fast(col.R)
	g = linearize_fast(col.G)
	b = linearize_fast(col.B)
	return
}

// Negative values, from colors outside the gamut, mirror the curve, as in CSS
// Color Level 4.
func delinearize(v float64) float64 {
	if v < 0 {
		return -delinearize(-v)
	}
	if v <= 0.0031308 {
		return 12.92 * v
	}
	return 1.055*math.Pow(v, 1.0/2.4) - 0.055
}

// LinearRgb creates an sRGB color out of the given linear RGB color (see http://www.sjbrown.co.uk/2004/05/14/gamma-correct-rendering/).
func LinearRgb(r, g, b float64) Color {
	return Color{delinearize(r), delinearize(g), delinearize(b)}
}

// delinearize_fast approximates delinearize with three polynomials of degree
// 5 that minimize the largest error, which is 0.039/255. doc/fast_linear_fit.py
// derives the coefficients. Near black, sRGB is linear, so that segment is
// computed exactly.
func delinearize_fast(v float64) float64 {
	if v <= 0.0031308 {
		return 12.92 * v
	}
	if v <= 0.03 {
		x := v - 0.0165654
		x2 := x * x
		return (0.13598632852400017 + 4.852182500441601*x) + x2*((-74.81533461617752+1313.1667865303536*x)+x2*(-221941.32217016025+14344675.364030847*x))
	}
	if v <= 0.2 {
		x := v - 0.115
		x2 := x * x
		return (0.3733153594484679 + 1.5583179025185965*x) + x2*((-3.6831348781460527+13.333935533169834*x)+x2*(-180.521918426624+1520.093864139579*x))
	}
	x := v - 0.6
	x2 := x * x
	return (0.7976389176890244 + 0.5931410757381813*x) + x2*((-0.27748766680377446+0.21832932376529054*x)+x2*(-0.4241174695550026+0.6353408964008362*x))
}

// FastLinearRgb is much faster than and almost as accurate as LinearRgb.
// BUT it is important to NOTE that they only produce good results for valid inputs r,g,b in [0,1].
func FastLinearRgb(r, g, b float64) Color {
	return Color{delinearize_fast(r), delinearize_fast(g), delinearize_fast(b)}
}

// xyzToLinearRgb converts XYZ to linear sRGB. It is the inverse of the matrix in
// LinearRgbToXyz. Both match CSS Color 4,
// https://www.w3.org/TR/css-color-4/#color-conversion-code
var xyzToLinearRgb = [3][3]float64{
	{3.2409699419045214, -1.5373831775700935, -0.49861076029300328},
	{-0.96924363628087983, 1.8759675015077207, 0.041555057407175613},
	{0.055630079696993609, -0.20397695888897657, 1.0569715142428786},
}

// XyzToLinearRgb converts from CIE XYZ-space to Linear RGB space.
func XyzToLinearRgb(x, y, z float64) (r, g, b float64) {
	m := &xyzToLinearRgb
	r = m[0][0]*x + m[0][1]*y + m[0][2]*z
	g = m[1][0]*x + m[1][1]*y + m[1][2]*z
	b = m[2][0]*x + m[2][1]*y + m[2][2]*z
	return
}

func LinearRgbToXyz(r, g, b float64) (x, y, z float64) {
	x = 0.41239079926595948*r + 0.35758433938387796*g + 0.18048078840183429*b
	y = 0.21263900587151036*r + 0.71516867876775593*g + 0.072192315360733715*b
	z = 0.019330818715591851*r + 0.11919477979462599*g + 0.95053215224966058*b
	return
}

// BlendLinearRgb blends two colors in the Linear RGB color-space.
// Unlike BlendRgb, this will not produce dark color around the center.
// t == 0 gives c1 and t == 1 gives c2, up to floating point rounding.
func (c1 Color) BlendLinearRgb(c2 Color, t float64) Color {
	r1, g1, b1 := c1.LinearRgb()
	r2, g2, b2 := c2.LinearRgb()
	return LinearRgb(
		r1+t*(r2-r1),
		g1+t*(g2-g1),
		b1+t*(b2-b1),
	)
}

/// XYZ ///
///////////
// http://www.sjbrown.co.uk/2004/05/14/gamma-correct-rendering/

func (col Color) Xyz() (x, y, z float64) {
	return LinearRgbToXyz(col.LinearRgb())
}

func Xyz(x, y, z float64) Color {
	return LinearRgb(XyzToLinearRgb(x, y, z))
}

/// xyY ///
///////////
// http://www.brucelindbloom.com/Eqn_XYZ_to_xyY.html

// Well, the name is bad, since it's xyY but Golang needs me to start with a
// capital letter to make the method public.
func XyzToXyy(X, Y, Z float64) (x, y, Yout float64) {
	return XyzToXyyWhiteRef(X, Y, Z, D65)
}

func XyzToXyyWhiteRef(X, Y, Z float64, wref [3]float64) (x, y, Yout float64) {
	Yout = Y
	N := X + Y + Z
	if math.Abs(N) < 1e-14 {
		// When we have black, Bruce Lindbloom recommends to use
		// the reference white's chromacity for x and y.
		x = wref[0] / (wref[0] + wref[1] + wref[2])
		y = wref[1] / (wref[0] + wref[1] + wref[2])
	} else {
		x = X / N
		y = Y / N
	}
	return
}

func XyyToXyz(x, y, Y float64) (X, Yout, Z float64) {
	Yout = Y

	if -1e-14 < y && y < 1e-14 {
		X = 0.0
		Z = 0.0
	} else {
		X = Y / y * x
		Z = Y / y * (1.0 - x - y)
	}

	return
}

// Converts the given color to CIE xyY space using D65 as reference white.
// (Note that the reference white is only used for black input.)
// x, y and Y are in [0..1]
func (col Color) Xyy() (x, y, Y float64) {
	return XyzToXyy(col.Xyz())
}

// Converts the given color to CIE xyY space, taking into account
// a given reference white. (i.e. the monitor's white)
// (Note that the reference white is only used for black input.)
// x, y and Y are in [0..1]
func (col Color) XyyWhiteRef(wref [3]float64) (x, y, Y float64) {
	X, Y2, Z := col.Xyz()
	return XyzToXyyWhiteRef(X, Y2, Z, wref)
}

// Generates a color by using data given in CIE xyY space.
// x, y and Y are in [0..1]
func Xyy(x, y, Y float64) Color {
	return Xyz(XyyToXyz(x, y, Y))
}

/// L*a*b* ///
//////////////
// http://en.wikipedia.org/wiki/Lab_color_space#CIELAB-CIEXYZ_conversions
// For L*a*b*, we need to L*a*b*<->XYZ->RGB and the first one is device dependent.

// The constants of the CIE L* function: L* = kappa*Y up to Y = epsilon, and
// 116*cbrt(Y) - 16 above it, for L* in [0..100].
const (
	kappa   = 24389.0 / 27.0  // (29/3)^3
	epsilon = 216.0 / 24389.0 // (6/29)^3
)

func lab_f(t float64) float64 {
	if t > epsilon {
		return math.Cbrt(t)
	}
	return t/3.0*29.0/6.0*29.0/6.0 + 4.0/29.0
}

func XyzToLab(x, y, z float64) (l, a, b float64) {
	// Use D65 white as reference point by default.
	// http://www.fredmiranda.com/forum/topic/1035332
	// http://en.wikipedia.org/wiki/Standard_illuminant
	return XyzToLabWhiteRef(x, y, z, D65)
}

func XyzToLabWhiteRef(x, y, z float64, wref [3]float64) (l, a, b float64) {
	fy := lab_f(y / wref[1])
	l = 1.16*fy - 0.16
	a = 5.0 * (lab_f(x/wref[0]) - fy)
	b = 2.0 * (fy - lab_f(z/wref[2]))
	return
}

func lab_finv(t float64) float64 {
	if t > 6.0/29.0 {
		return t * t * t
	}
	return 3.0 * 6.0 / 29.0 * 6.0 / 29.0 * (t - 4.0/29.0)
}

func LabToXyz(l, a, b float64) (x, y, z float64) {
	// D65 white (see above).
	return LabToXyzWhiteRef(l, a, b, D65)
}

func LabToXyzWhiteRef(l, a, b float64, wref [3]float64) (x, y, z float64) {
	l2 := (l + 0.16) / 1.16
	x = wref[0] * lab_finv(l2+a/5.0)
	y = wref[1] * lab_finv(l2)
	z = wref[2] * lab_finv(l2-b/2.0)
	return
}

// Converts the given color to CIE L*a*b* space using D65 as reference white.
func (col Color) Lab() (l, a, b float64) {
	return XyzToLab(col.Xyz())
}

// Converts the given color to CIE L*a*b* space relative to the reference white
// wref. The color is first adapted from D65 to wref with the Bradford transform,
// so that white stays white: with D50 this gives the Lab of CSS Color Level 4
// and ICC profiles.
func (col Color) LabWhiteRef(wref [3]float64) (l, a, b float64) {
	x, y, z := col.Xyz()
	x, y, z = bradfordAdapt(x, y, z, D65, wref)
	return XyzToLabWhiteRef(x, y, z, wref)
}

// Generates a color by using data given in CIE L*a*b* space using D65 as reference white.
// WARNING: many combinations of `l`, `a`, and `b` values do not have corresponding
// valid RGB values, check the FAQ in the README if you're unsure.
func Lab(l, a, b float64) Color {
	return Xyz(LabToXyz(l, a, b))
}

// Generates a color by using data given in CIE L*a*b* space relative to the
// reference white wref, adapting it to D65 with the Bradford transform.
func LabWhiteRef(l, a, b float64, wref [3]float64) Color {
	x, y, z := LabToXyzWhiteRef(l, a, b, wref)
	return Xyz(bradfordAdapt(x, y, z, wref, D65))
}

// DistanceLab is a good measure of visual similarity between two colors!
// A result of 0 would mean identical colors, while a result of 1 or higher
// means the colors differ a lot.
func (c1 Color) DistanceLab(c2 Color) float64 {
	l1, a1, b1 := c1.Lab()
	l2, a2, b2 := c2.Lab()
	return math.Sqrt(sq(l1-l2) + sq(a1-a2) + sq(b1-b2))
}

// DistanceCIE76 is the same as DistanceLab.
func (c1 Color) DistanceCIE76(c2 Color) float64 {
	return c1.DistanceLab(c2)
}

// Uses the CIE94 formula to calculate color distance. More accurate than
// DistanceLab, but also more work.
//
// The order matters: CIE94 weighs the differences by the chroma of a reference
// color, which is cl here. Swapping the colors can change the distance a lot.
func (cl Color) DistanceCIE94(cr Color) float64 {
	l1, a1, b1 := cl.Lab()
	l2, a2, b2 := cr.Lab()

	// NOTE: Since all those formulas expect L,a,b values 100x larger than we
	//       have them in this library, we either need to adjust all constants
	//       in the formula, or convert the ranges of L,a,b before, and then
	//       scale the distances down again. The latter is less error-prone.
	l1, a1, b1 = l1*100.0, a1*100.0, b1*100.0
	l2, a2, b2 = l2*100.0, a2*100.0, b2*100.0

	kl := 1.0 // 2.0 for textiles
	kc := 1.0
	kh := 1.0
	k1 := 0.045 // 0.048 for textiles
	k2 := 0.015 // 0.014 for textiles.

	deltaL := l1 - l2
	c1 := math.Sqrt(sq(a1) + sq(b1))
	c2 := math.Sqrt(sq(a2) + sq(b2))
	deltaCab := c1 - c2

	// Not taking Sqrt here for stability, and it's unnecessary.
	// It is never negative in exact arithmetic, but rounding can make it so.
	deltaHab2 := math.Max(0, sq(a1-a2)+sq(b1-b2)-sq(deltaCab))
	sl := 1.0
	sc := 1.0 + k1*c1
	sh := 1.0 + k2*c1

	vL2 := sq(deltaL / (kl * sl))
	vC2 := sq(deltaCab / (kc * sc))
	vH2 := deltaHab2 / sq(kh*sh)

	return math.Sqrt(vL2+vC2+vH2) * 0.01 // See above.
}

// DistanceCIEDE2000 uses the Delta E 2000 formula to calculate color
// distance. It is more expensive but more accurate than both DistanceLab
// and DistanceCIE94.
func (cl Color) DistanceCIEDE2000(cr Color) float64 {
	return cl.DistanceCIEDE2000klch(cr, 1.0, 1.0, 1.0)
}

// DistanceCIEDE2000klch uses the Delta E 2000 formula with custom values
// for the weighting factors kL, kC, and kH.
func (cl Color) DistanceCIEDE2000klch(cr Color, kl, kc, kh float64) float64 {
	l1, a1, b1 := cl.Lab()
	l2, a2, b2 := cr.Lab()

	// As with CIE94, we scale up the ranges of L,a,b beforehand and scale
	// them down again afterwards.
	l1, a1, b1 = l1*100.0, a1*100.0, b1*100.0
	l2, a2, b2 = l2*100.0, a2*100.0, b2*100.0

	cab1 := math.Sqrt(sq(a1) + sq(b1))
	cab2 := math.Sqrt(sq(a2) + sq(b2))
	cabmean := (cab1 + cab2) / 2

	g := 0.5 * (1 - math.Sqrt(math.Pow(cabmean, 7)/(math.Pow(cabmean, 7)+math.Pow(25, 7))))
	ap1 := (1 + g) * a1
	ap2 := (1 + g) * a2
	cp1 := math.Sqrt(sq(ap1) + sq(b1))
	cp2 := math.Sqrt(sq(ap2) + sq(b2))

	hp1 := 0.0
	if b1 != ap1 || ap1 != 0 {
		hp1 = math.Atan2(b1, ap1)
		if hp1 < 0 {
			hp1 += math.Pi * 2
		}
		hp1 *= 180 / math.Pi
	}
	hp2 := 0.0
	if b2 != ap2 || ap2 != 0 {
		hp2 = math.Atan2(b2, ap2)
		if hp2 < 0 {
			hp2 += math.Pi * 2
		}
		hp2 *= 180 / math.Pi
	}

	deltaLp := l2 - l1
	deltaCp := cp2 - cp1
	dhp := 0.0
	cpProduct := cp1 * cp2
	if cpProduct != 0 {
		dhp = hp2 - hp1
		if dhp > 180 {
			dhp -= 360
		} else if dhp < -180 {
			dhp += 360
		}
	}
	deltaHp := 2 * math.Sqrt(cpProduct) * math.Sin(dhp/2*math.Pi/180)

	lpmean := (l1 + l2) / 2
	cpmean := (cp1 + cp2) / 2
	hpmean := hp1 + hp2
	if cpProduct != 0 {
		hpmean /= 2
		if math.Abs(hp1-hp2) > 180 {
			if hp1+hp2 < 360 {
				hpmean += 180
			} else {
				hpmean -= 180
			}
		}
	}

	t := 1 - 0.17*math.Cos((hpmean-30)*math.Pi/180) + 0.24*math.Cos(2*hpmean*math.Pi/180) + 0.32*math.Cos((3*hpmean+6)*math.Pi/180) - 0.2*math.Cos((4*hpmean-63)*math.Pi/180)
	deltaTheta := 30 * math.Exp(-sq((hpmean-275)/25))
	rc := 2 * math.Sqrt(math.Pow(cpmean, 7)/(math.Pow(cpmean, 7)+math.Pow(25, 7)))
	sl := 1 + (0.015*sq(lpmean-50))/math.Sqrt(20+sq(lpmean-50))
	sc := 1 + 0.045*cpmean
	sh := 1 + 0.015*cpmean*t
	rt := -math.Sin(2*deltaTheta*math.Pi/180) * rc

	return math.Sqrt(sq(deltaLp/(kl*sl))+sq(deltaCp/(kc*sc))+sq(deltaHp/(kh*sh))+rt*(deltaCp/(kc*sc))*(deltaHp/(kh*sh))) * 0.01
}

// BlendLab blends two colors in the L*a*b* color-space, which should result in a smoother blend.
// t == 0 gives c1 and t == 1 gives c2, up to floating point rounding.
func (c1 Color) BlendLab(c2 Color, t float64) Color {
	l1, a1, b1 := c1.Lab()
	l2, a2, b2 := c2.Lab()
	return Lab(l1+t*(l2-l1),
		a1+t*(a2-a1),
		b1+t*(b2-b1))
}

/// L*u*v* ///
//////////////
// http://en.wikipedia.org/wiki/CIELUV#XYZ_.E2.86.92_CIELUV_and_CIELUV_.E2.86.92_XYZ_conversions
// For L*u*v*, we need to L*u*v*<->XYZ<->RGB and the first one is device dependent.

func XyzToLuv(x, y, z float64) (l, a, b float64) {
	// Use D65 white as reference point by default.
	// http://www.fredmiranda.com/forum/topic/1035332
	// http://en.wikipedia.org/wiki/Standard_illuminant
	return XyzToLuvWhiteRef(x, y, z, D65)
}

func XyzToLuvWhiteRef(x, y, z float64, wref [3]float64) (l, u, v float64) {
	if y/wref[1] <= epsilon {
		l = y / wref[1] * kappa / 100.0
	} else {
		l = 1.16*math.Cbrt(y/wref[1]) - 0.16
	}
	ubis, vbis := xyz_to_uv(x, y, z)
	un, vn := xyz_to_uv(wref[0], wref[1], wref[2])
	u = 13.0 * l * (ubis - un)
	v = 13.0 * l * (vbis - vn)
	return
}

// For this part, we do as R's graphics.hcl does, not as wikipedia does.
// Or is it the same?
func xyz_to_uv(x, y, z float64) (u, v float64) {
	denom := x + 15.0*y + 3.0*z
	if denom == 0.0 {
		u, v = 0.0, 0.0
	} else {
		u = 4.0 * x / denom
		v = 9.0 * y / denom
	}
	return
}

func LuvToXyz(l, u, v float64) (x, y, z float64) {
	// D65 white (see above).
	return LuvToXyzWhiteRef(l, u, v, D65)
}

func LuvToXyzWhiteRef(l, u, v float64, wref [3]float64) (x, y, z float64) {
	// y = wref[1] * lab_finv((l + 0.16) / 1.16)
	if l <= 0.08 {
		y = wref[1] * l * 100.0 / kappa
	} else {
		y = wref[1] * cub((l+0.16)/1.16)
	}
	un, vn := xyz_to_uv(wref[0], wref[1], wref[2])
	if l != 0.0 {
		ubis := u/(13.0*l) + un
		vbis := v/(13.0*l) + vn
		x = y * 9.0 * ubis / (4.0 * vbis)
		z = y * (12.0 - 3.0*ubis - 20.0*vbis) / (4.0 * vbis)
	} else {
		x, z = 0.0, 0.0
	}
	return
}

// Converts the given color to CIE L*u*v* space using D65 as reference white.
// L* is in [0..1] and both u* and v* are in about [-1..1]
func (col Color) Luv() (l, u, v float64) {
	return XyzToLuv(col.Xyz())
}

// Converts the given color to CIE L*u*v* space relative to the reference white
// wref. The color is first adapted from D65 to wref with the Bradford transform,
// so that white stays white.
// L* is in [0..1] and both u* and v* are in about [-1..1]
func (col Color) LuvWhiteRef(wref [3]float64) (l, u, v float64) {
	x, y, z := col.Xyz()
	x, y, z = bradfordAdapt(x, y, z, D65, wref)
	return XyzToLuvWhiteRef(x, y, z, wref)
}

// Generates a color by using data given in CIE L*u*v* space using D65 as reference white.
// L* is in [0..1] and both u* and v* are in about [-1..1]
// WARNING: many combinations of `l`, `u`, and `v` values do not have corresponding
// valid RGB values, check the FAQ in the README if you're unsure.
func Luv(l, u, v float64) Color {
	return Xyz(LuvToXyz(l, u, v))
}

// Generates a color by using data given in CIE L*u*v* space relative to the
// reference white wref, adapting it to D65 with the Bradford transform.
// L* is in [0..1] and both u* and v* are in about [-1..1]
func LuvWhiteRef(l, u, v float64, wref [3]float64) Color {
	x, y, z := LuvToXyzWhiteRef(l, u, v, wref)
	return Xyz(bradfordAdapt(x, y, z, wref, D65))
}

// DistanceLuv is a good measure of visual similarity between two colors!
// A result of 0 would mean identical colors, while a result of 1 or higher
// means the colors differ a lot.
func (c1 Color) DistanceLuv(c2 Color) float64 {
	l1, u1, v1 := c1.Luv()
	l2, u2, v2 := c2.Luv()
	return math.Sqrt(sq(l1-l2) + sq(u1-u2) + sq(v1-v2))
}

// BlendLuv blends two colors in the CIE-L*u*v* color-space, which should result in a smoother blend.
// t == 0 gives c1 and t == 1 gives c2, up to floating point rounding.
func (c1 Color) BlendLuv(c2 Color, t float64) Color {
	l1, u1, v1 := c1.Luv()
	l2, u2, v2 := c2.Luv()
	return Luv(l1+t*(l2-l1),
		u1+t*(u2-u1),
		v1+t*(v2-v1))
}

/// HCL ///
///////////
// HCL is nothing else than L*a*b* in cylindrical coordinates!
// (this was wrong on English wikipedia, I fixed it, let's hope the fix stays.)
// But it is widely popular since it is a "correct HSV"
// http://www.hunterlab.com/appnotes/an09_96a.pdf

// Converts the given color to HCL space using D65 as reference white.
// H values are in [0..360], C and L values are in [0..1] although C can overshoot 1.0
func (col Color) Hcl() (h, c, l float64) {
	return col.HclWhiteRef(D65)
}

func LabToHcl(L, a, b float64) (h, c, l float64) {
	c, h = chromaHue(a, b)
	return h, c, L
}

// Converts the given color to HCL space relative to the reference white wref,
// adapting it from D65 with the Bradford transform (see LabWhiteRef).
// H values are in [0..360], C and L values are in [0..1]
func (col Color) HclWhiteRef(wref [3]float64) (h, c, l float64) {
	L, a, b := col.LabWhiteRef(wref)
	return LabToHcl(L, a, b)
}

// Generates a color by using data given in HCL space using D65 as reference white.
// H values are in [0..360], C and L values are in [0..1]
// WARNING: many combinations of `h`, `c`, and `l` values do not have corresponding
// valid RGB values, check the FAQ in the README if you're unsure.
func Hcl(h, c, l float64) Color {
	return HclWhiteRef(h, c, l, D65)
}

func HclToLab(h, c, l float64) (L, a, b float64) {
	H := h * math.Pi / 180
	a = c * math.Cos(H)
	b = c * math.Sin(H)
	L = l
	return
}

// Generates a color by using data given in HCL space relative to the reference
// white wref, adapting it to D65 with the Bradford transform (see LabWhiteRef).
// H values are in [0..360], C and L values are in [0..1]
func HclWhiteRef(h, c, l float64, wref [3]float64) Color {
	L, a, b := HclToLab(h, c, l)
	return LabWhiteRef(L, a, b, wref)
}

// BlendHcl blends two colors in the CIE-L*C*h° color-space, which should result in a smoother blend.
// t == 0 gives c1 and t == 1 gives c2, up to floating point rounding.
func (col1 Color) BlendHcl(col2 Color, t float64) Color {
	h1, c1, l1 := col1.Hcl()
	h2, c2, l2 := col2.Hcl()

	return Hcl(blendHue(h1, c1, h2, c2, t, achromaticLCh), c1+t*(c2-c1), l1+t*(l2-l1))
}

// LuvLch

// Converts the given color to LuvLCh space using D65 as reference white.
// h values are in [0..360], C and L values are in [0..1] although C can overshoot 1.0
func (col Color) LuvLCh() (l, c, h float64) {
	return col.LuvLChWhiteRef(D65)
}

func LuvToLuvLCh(L, u, v float64) (l, c, h float64) {
	c, h = chromaHue(u, v)
	return L, c, h
}

// Converts the given color to LuvLCh space relative to the reference white wref,
// adapting it from D65 with the Bradford transform (see LuvWhiteRef).
// h values are in [0..360], c and l values are in [0..1]
func (col Color) LuvLChWhiteRef(wref [3]float64) (l, c, h float64) {
	return LuvToLuvLCh(col.LuvWhiteRef(wref))
}

// Generates a color by using data given in LuvLCh space using D65 as reference white.
// h values are in [0..360], C and L values are in [0..1]
// WARNING: many combinations of `l`, `c`, and `h` values do not have corresponding
// valid RGB values, check the FAQ in the README if you're unsure.
func LuvLCh(l, c, h float64) Color {
	return LuvLChWhiteRef(l, c, h, D65)
}

func LuvLChToLuv(l, c, h float64) (L, u, v float64) {
	H := h * math.Pi / 180
	u = c * math.Cos(H)
	v = c * math.Sin(H)
	L = l
	return
}

// Generates a color by using data given in LuvLCh space relative to the reference
// white wref, adapting it to D65 with the Bradford transform (see LuvWhiteRef).
// h values are in [0..360], C and L values are in [0..1]
func LuvLChWhiteRef(l, c, h float64, wref [3]float64) Color {
	L, u, v := LuvLChToLuv(l, c, h)
	return LuvWhiteRef(L, u, v, wref)
}

// BlendLuvLCh blends two colors in the cylindrical CIELUV color space.
// t == 0 gives c1 and t == 1 gives c2, up to floating point rounding.
func (col1 Color) BlendLuvLCh(col2 Color, t float64) Color {
	l1, c1, h1 := col1.LuvLCh()
	l2, c2, h2 := col2.LuvLCh()

	return LuvLCh(l1+t*(l2-l1), c1+t*(c2-c1), blendHue(h1, c1, h2, c2, t, achromaticLCh))
}

/// OkLab ///
///////////

func (col Color) OkLab() (l, a, b float64) {
	return XyzToOkLab(col.Xyz())
}

func OkLab(l, a, b float64) Color {
	return Xyz(OkLabToXyz(l, a, b))
}

// The OkLab matrices from CSS Color 4, https://www.w3.org/TR/css-color-4/#color-conversion-code
// xyzToLms and lmsToOkLab convert XYZ to OkLab, with a cube root in between.
// okLabToLms and lmsToXyz are their inverses.
var (
	xyzToLms = [3][3]float64{
		{0.8190224379967030, 0.3619062600528904, -0.1288737815209879},
		{0.0329836539323885, 0.9292868615863434, 0.0361446663506424},
		{0.0481771893596242, 0.2642395317527308, 0.6335478284694309},
	}
	lmsToOkLab = [3][3]float64{
		{0.2104542683093140, 0.7936177747023054, -0.0040720430116193},
		{1.9779985324311684, -2.4285922420485799, 0.4505937096174110},
		{0.0259040424655478, 0.7827717124575296, -0.8086757549230774},
	}
	okLabToLms = [3][3]float64{
		{1.0, 0.3963377773761749, 0.2158037573099136},
		{1.0, -0.1055613458156586, -0.0638541728258133},
		{1.0, -0.0894841775298119, -1.2914855480194092},
	}
	lmsToXyz = [3][3]float64{
		{1.2268798758459243, -0.5578149944602171, 0.2813910456659647},
		{-0.0405757452148008, 1.1122868032803170, -0.0717110580655164},
		{-0.0763729366746601, -0.4214933324022432, 1.5869240198367816},
	}
)

func XyzToOkLab(x, y, z float64) (l, a, b float64) {
	lms := mul3(xyzToLms, [3]float64{x, y, z})
	lab := mul3(lmsToOkLab, [3]float64{math.Cbrt(lms[0]), math.Cbrt(lms[1]), math.Cbrt(lms[2])})
	return lab[0], lab[1], lab[2]
}

func OkLabToXyz(l, a, b float64) (x, y, z float64) {
	lms := mul3(okLabToLms, [3]float64{l, a, b})
	xyz := mul3(lmsToXyz, [3]float64{lms[0] * lms[0] * lms[0], lms[1] * lms[1] * lms[1], lms[2] * lms[2] * lms[2]})
	return xyz[0], xyz[1], xyz[2]
}

// BlendOkLab blends two colors in the OkLab color-space, which should result in a better blend (even compared to BlendLab).
// t == 0 gives c1 and t == 1 gives c2, up to floating point rounding.
func (c1 Color) BlendOkLab(c2 Color, t float64) Color {
	l1, a1, b1 := c1.OkLab()
	l2, a2, b2 := c2.OkLab()
	return OkLab(l1+t*(l2-l1),
		a1+t*(a2-a1),
		b1+t*(b2-b1))
}

// DistanceOkLab calculates the distance between two colors in OkLab. It agrees
// better with DistanceCIEDE2000 than DistanceLab does, and it is faster than
// DistanceCIEDE2000, which is still the most accurate.
//
// This is not the plain Euclidean distance between OkLab values. It is the
// ΔEOKr2 formula of CSS Color Level 4, which doubles a and b, because OkLab
// under-estimates differences in colorfulness, and which adjusts the lightness
// with the "toe" by Björn Ottosson, the author of OkLab.
//
// Sources:
//
//	https://drafts.csswg.org/css-color-4/#color-difference-OK2r
//	https://bottosson.github.io/posts/colorpicker/#intermission---a-new-lightness-estimate-for-oklab
//	https://github.com/w3c/csswg-drafts/issues/6642#issuecomment-945714988
func (c1 Color) DistanceOkLab(c2 Color) float64 {
	l1, a1, b1 := c1.OkLab()
	l2, a2, b2 := c2.OkLab()
	return math.Sqrt(sq(toe(l1)-toe(l2)) + sq(2*(a1-a2)) + sq(2*(b1-b2)))
}

/// OkLch ///
///////////

func (col Color) OkLch() (l, c, h float64) {
	return OkLabToOkLch(col.OkLab())
}

func OkLch(l, c, h float64) Color {
	return Xyz(OkLchToXyz(l, c, h))
}

func XyzToOkLch(x, y, z float64) (float64, float64, float64) {
	l, c, h := OkLabToOkLch(XyzToOkLab(x, y, z))
	return l, c, h
}

func OkLchToXyz(l, c, h float64) (float64, float64, float64) {
	x, y, z := OkLabToXyz(OkLchToOkLab(l, c, h))
	return x, y, z
}

func OkLabToOkLch(l, a, b float64) (float64, float64, float64) {
	c, h := chromaHue(a, b)
	return l, c, h
}

func OkLchToOkLab(l, c, h float64) (float64, float64, float64) {
	h *= math.Pi / 180
	a := c * math.Cos(h)
	b := c * math.Sin(h)
	return l, a, b
}

// BlendOkLch blends two colors in the OkLch color-space, which should result in a better blend (even compared to BlendHcl).
// t == 0 gives c1 and t == 1 gives c2, up to floating point rounding.
func (col1 Color) BlendOkLch(col2 Color, t float64) Color {
	l1, c1, h1 := col1.OkLch()
	l2, c2, h2 := col2.OkLch()

	return OkLch(l1+t*(l2-l1), c1+t*(c2-c1), blendHue(h1, c1, h2, c2, t, achromaticOkLCh))
}
