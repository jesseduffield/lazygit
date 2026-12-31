package colorful

import "math"

// Wide-gamut RGB color spaces from CSS Color Level 4.
// https://www.w3.org/TR/css-color-4/#color-conversion-code

/// Bradford ///
////////////////
// Bradford chromatic adaptation between D50 and D65 illuminants.

func D50ToD65(x, y, z float64) (xo, yo, zo float64) {
	xo = 0.955473421488075*x - 0.02309845494876471*y + 0.06325924320057072*z
	yo = -0.0283697093338637*x + 1.0099953980813041*y + 0.021041441191917323*z
	zo = 0.012314014864481998*x - 0.020507649298898964*y + 1.330365926242124*z
	return
}

func D65ToD50(x, y, z float64) (xo, yo, zo float64) {
	xo = 1.0479297925449969*x + 0.022946870601609652*y - 0.05019226628920524*z
	yo = 0.02962780877005599*x + 0.9904344267538799*y - 0.017073799063418826*z
	zo = -0.009243040646204504*x + 0.015055191490298152*y + 0.7518742814281371*z
	return
}

// bradfordM is the Bradford cone response matrix, as used by CSS Color Level 4.
var bradfordM = [3][3]float64{
	{0.8951, 0.2664, -0.1614},
	{-0.7502, 1.7135, 0.0367},
	{0.0389, -0.0685, 1.0296},
}

var bradfordMInv = inv3(bradfordM)

// bradfordAdapt converts XYZ values relative to the white point `from` into
// XYZ values relative to the white point `to`, using the Bradford transform.
func bradfordAdapt(x, y, z float64, from, to [3]float64) (xo, yo, zo float64) {
	if from == to {
		return x, y, z
	}
	src := mul3(bradfordM, from)
	dst := mul3(bradfordM, to)
	cone := mul3(bradfordM, [3]float64{x, y, z})
	for i := range cone {
		cone[i] *= dst[i] / src[i]
	}
	out := mul3(bradfordMInv, cone)
	return out[0], out[1], out[2]
}

func mul3(m [3][3]float64, v [3]float64) [3]float64 {
	return [3]float64{
		m[0][0]*v[0] + m[0][1]*v[1] + m[0][2]*v[2],
		m[1][0]*v[0] + m[1][1]*v[1] + m[1][2]*v[2],
		m[2][0]*v[0] + m[2][1]*v[1] + m[2][2]*v[2],
	}
}

func inv3(m [3][3]float64) [3][3]float64 {
	c00 := m[1][1]*m[2][2] - m[1][2]*m[2][1]
	c01 := m[1][2]*m[2][0] - m[1][0]*m[2][2]
	c02 := m[1][0]*m[2][1] - m[1][1]*m[2][0]
	det := m[0][0]*c00 + m[0][1]*c01 + m[0][2]*c02
	return [3][3]float64{
		{c00 / det, (m[0][2]*m[2][1] - m[0][1]*m[2][2]) / det, (m[0][1]*m[1][2] - m[0][2]*m[1][1]) / det},
		{c01 / det, (m[0][0]*m[2][2] - m[0][2]*m[2][0]) / det, (m[0][2]*m[1][0] - m[0][0]*m[1][2]) / det},
		{c02 / det, (m[0][1]*m[2][0] - m[0][0]*m[2][1]) / det, (m[0][0]*m[1][1] - m[0][1]*m[1][0]) / det},
	}
}

/// XYZ D50 ///
///////////////

func XyzD50(x, y, z float64) Color {
	return Xyz(D50ToD65(x, y, z))
}

func (col Color) XyzD50() (x, y, z float64) {
	return D65ToD50(col.Xyz())
}

/// Display P3 ///
//////////////////
// Uses the sRGB transfer function with DCI-P3 primaries.

func DisplayP3ToLinearRgb(r, g, b float64) (rl, gl, bl float64) {
	rl = linearize(r)
	gl = linearize(g)
	bl = linearize(b)
	return
}

func LinearDisplayP3ToXyz(r, g, b float64) (x, y, z float64) {
	x = 0.4865709486482162*r + 0.26566769316909306*g + 0.1982172852343625*b
	y = 0.2289745640697488*r + 0.6917385218365064*g + 0.079286914093745*b
	z = 0.04511338185890264*g + 1.043944368900976*b
	return
}

func XyzToLinearDisplayP3(x, y, z float64) (r, g, b float64) {
	r = 2.493496911941425*x - 0.9313836179191239*y - 0.40271078445071684*z
	g = -0.8294889695615747*x + 1.7626640603183463*y + 0.023624685841943577*z
	b = 0.035845830243784335*x - 0.07617238926804182*y + 0.9568845240076872*z
	return
}

func DisplayP3(r, g, b float64) Color {
	rl, gl, bl := DisplayP3ToLinearRgb(r, g, b)
	x, y, z := LinearDisplayP3ToXyz(rl, gl, bl)
	return Xyz(x, y, z)
}

func (col Color) DisplayP3() (r, g, b float64) {
	x, y, z := col.Xyz()
	rl, gl, bl := XyzToLinearDisplayP3(x, y, z)
	r = delinearize(rl)
	g = delinearize(gl)
	b = delinearize(bl)
	return
}

// BlendDisplayP3 blends two colors in the Display P3 color-space.
// t == 0 gives c1 and t == 1 gives c2, up to floating point rounding.
func (c1 Color) BlendDisplayP3(c2 Color, t float64) Color {
	r1, g1, b1 := c1.DisplayP3()
	r2, g2, b2 := c2.DisplayP3()
	return DisplayP3(
		r1+t*(r2-r1),
		g1+t*(g2-g1),
		b1+t*(b2-b1))
}

/// A98 RGB ///
///////////////
// Adobe RGB (1998) color space.

func linearizeA98(v float64) float64 {
	sign := 1.0
	if v < 0 {
		sign = -1.0
		v = -v
	}
	return sign * math.Pow(v, 563.0/256.0)
}

func delinearizeA98(v float64) float64 {
	sign := 1.0
	if v < 0 {
		sign = -1.0
		v = -v
	}
	return sign * math.Pow(v, 256.0/563.0)
}

func A98RgbToLinearRgb(r, g, b float64) (rl, gl, bl float64) {
	rl = linearizeA98(r)
	gl = linearizeA98(g)
	bl = linearizeA98(b)
	return
}

func LinearA98RgbToXyz(r, g, b float64) (x, y, z float64) {
	x = 0.5766690429101305*r + 0.1855582379065463*g + 0.1882286462349947*b
	y = 0.29734497525053605*r + 0.6273635662554661*g + 0.07529145849399788*b
	z = 0.02703136138641234*r + 0.07068885253582723*g + 0.9913375368376388*b
	return
}

func XyzToLinearA98Rgb(x, y, z float64) (r, g, b float64) {
	r = 2.0415879038107327*x - 0.5650069742788597*y - 0.34473135077832956*z
	g = -0.9692436362808795*x + 1.8759675015077202*y + 0.04155505740717559*z
	b = 0.013444280632031142*x - 0.11836239223101838*y + 1.0151749943912054*z
	return
}

func A98Rgb(r, g, b float64) Color {
	rl, gl, bl := A98RgbToLinearRgb(r, g, b)
	x, y, z := LinearA98RgbToXyz(rl, gl, bl)
	return Xyz(x, y, z)
}

func (col Color) A98Rgb() (r, g, b float64) {
	x, y, z := col.Xyz()
	rl, gl, bl := XyzToLinearA98Rgb(x, y, z)
	r = delinearizeA98(rl)
	g = delinearizeA98(gl)
	b = delinearizeA98(bl)
	return
}

// BlendA98Rgb blends two colors in the A98 RGB color-space.
// t == 0 gives c1 and t == 1 gives c2, up to floating point rounding.
func (c1 Color) BlendA98Rgb(c2 Color, t float64) Color {
	r1, g1, b1 := c1.A98Rgb()
	r2, g2, b2 := c2.A98Rgb()
	return A98Rgb(
		r1+t*(r2-r1),
		g1+t*(g2-g1),
		b1+t*(b2-b1))
}

/// ProPhoto RGB ///
////////////////////
// ProPhoto RGB (ROMM RGB) uses D50 illuminant.

func linearizeProPhoto(v float64) float64 {
	if v < 0 {
		return -linearizeProPhoto(-v)
	}
	if v <= 16.0/512.0 {
		return v / 16.0
	}
	return math.Pow(v, 1.8)
}

func delinearizeProPhoto(v float64) float64 {
	if v < 0 {
		return -delinearizeProPhoto(-v)
	}
	if v < 1.0/512.0 {
		return 16.0 * v
	}
	return math.Pow(v, 1.0/1.8)
}

func ProPhotoRgbToLinearRgb(r, g, b float64) (rl, gl, bl float64) {
	rl = linearizeProPhoto(r)
	gl = linearizeProPhoto(g)
	bl = linearizeProPhoto(b)
	return
}

func LinearProPhotoRgbToXyzD50(r, g, b float64) (x, y, z float64) {
	x = 0.7977666449006423*r + 0.13518129740053308*g + 0.0313477341283922*b
	y = 0.2880748288194013*r + 0.711835234241873*g + 0.00008993693872564*b
	z = 0.8251046025104602 * b
	return
}

func XyzD50ToLinearProPhotoRgb(x, y, z float64) (r, g, b float64) {
	r = 1.3457868816471583*x - 0.25557208737979464*y - 0.05110186497554526*z
	g = -0.5446307051249019*x + 1.5082477428451468*y + 0.02052744743642139*z
	b = 1.2119675456389452 * z
	return
}

func ProPhotoRgb(r, g, b float64) Color {
	rl, gl, bl := ProPhotoRgbToLinearRgb(r, g, b)
	x, y, z := LinearProPhotoRgbToXyzD50(rl, gl, bl)
	return XyzD50(x, y, z)
}

func (col Color) ProPhotoRgb() (r, g, b float64) {
	x, y, z := col.XyzD50()
	rl, gl, bl := XyzD50ToLinearProPhotoRgb(x, y, z)
	r = delinearizeProPhoto(rl)
	g = delinearizeProPhoto(gl)
	b = delinearizeProPhoto(bl)
	return
}

// BlendProPhotoRgb blends two colors in the ProPhoto RGB color-space.
// t == 0 gives c1 and t == 1 gives c2, up to floating point rounding.
func (c1 Color) BlendProPhotoRgb(c2 Color, t float64) Color {
	r1, g1, b1 := c1.ProPhotoRgb()
	r2, g2, b2 := c2.ProPhotoRgb()
	return ProPhotoRgb(
		r1+t*(r2-r1),
		g1+t*(g2-g1),
		b1+t*(b2-b1))
}

/// Rec. 2020 ///
/////////////////
// ITU-R BT.2020 color space. Like CSS, this uses the transfer function of
// BT.2020 displays, the 2.4 gamma of ITU-R BT.1886, and not the one BT.2020
// defines for cameras.

func linearizeRec2020(v float64) float64 {
	if v < 0 {
		return -linearizeRec2020(-v)
	}
	return math.Pow(v, 2.4)
}

func delinearizeRec2020(v float64) float64 {
	if v < 0 {
		return -delinearizeRec2020(-v)
	}
	return math.Pow(v, 1.0/2.4)
}

func Rec2020ToLinearRgb(r, g, b float64) (rl, gl, bl float64) {
	rl = linearizeRec2020(r)
	gl = linearizeRec2020(g)
	bl = linearizeRec2020(b)
	return
}

func LinearRec2020ToXyz(r, g, b float64) (x, y, z float64) {
	x = 0.6369580483012914*r + 0.14461690358620832*g + 0.1688809751641721*b
	y = 0.2627002120112671*r + 0.6779980715188708*g + 0.05930171646986196*b
	z = 0.028072693049087428*g + 1.0609850577107909*b
	return
}

func XyzToLinearRec2020(x, y, z float64) (r, g, b float64) {
	r = 1.7166511879712674*x - 0.35567078377639233*y - 0.25336628137365974*z
	g = -0.666684351832489*x + 1.616481236634939*y + 0.0157685458139402*z
	b = 0.017639857445310783*x - 0.042770613257808524*y + 0.9421031212354738*z
	return
}

func Rec2020(r, g, b float64) Color {
	rl, gl, bl := Rec2020ToLinearRgb(r, g, b)
	x, y, z := LinearRec2020ToXyz(rl, gl, bl)
	return Xyz(x, y, z)
}

func (col Color) Rec2020() (r, g, b float64) {
	x, y, z := col.Xyz()
	rl, gl, bl := XyzToLinearRec2020(x, y, z)
	r = delinearizeRec2020(rl)
	g = delinearizeRec2020(gl)
	b = delinearizeRec2020(bl)
	return
}

// BlendRec2020 blends two colors in the Rec. 2020 color-space.
// t == 0 gives c1 and t == 1 gives c2, up to floating point rounding.
func (c1 Color) BlendRec2020(c2 Color, t float64) Color {
	r1, g1, b1 := c1.Rec2020()
	r2, g2, b2 := c2.Rec2020()
	return Rec2020(
		r1+t*(r2-r1),
		g1+t*(g2-g1),
		b1+t*(b2-b1))
}
