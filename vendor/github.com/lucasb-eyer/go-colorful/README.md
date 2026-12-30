go-colorful
===========

[![Go Reference](https://pkg.go.dev/badge/github.com/lucasb-eyer/go-colorful.svg)](https://pkg.go.dev/github.com/lucasb-eyer/go-colorful)
[![go reportcard](https://goreportcard.com/badge/github.com/lucasb-eyer/go-colorful)](https://goreportcard.com/report/github.com/lucasb-eyer/go-colorful)

A library for playing with colors in Go. Supports the two most recent major Go releases.

Why?
====
I love games. I make games. I love detail and I get lost in detail.
One such detail popped up during the development of [Memory Which Does Not Suck](https://github.com/lucasb-eyer/mwdns/),
when we wanted the server to assign the players random colors. Sometimes
two players got very similar colors, which bugged me. The very same evening,
[I want hue](http://tools.medialab.sciences-po.fr/iwanthue/) was the top post
on HackerNews' frontpage and showed me how to Do It Right™. Last but not
least, there was no library for handling color spaces available in go. Colorful
does just that and implements Go's `color.Color` interface.

What?
=====
Go-Colorful stores colors in RGB and provides methods from converting these to various color-spaces. Currently supported colorspaces are:

- **RGB:** All three of Red, Green and Blue in [0..1].
- **HSL:** Hue in [0..360], Saturation and Luminance in [0..1]. For legacy reasons; please forget that it exists. Only covers sRGB, so use `Clamped` first on colors outside it.
- **HSV:** Hue in [0..360], Saturation and Value in [0..1]. You're better off using Oklch or Okhsv, see below.
- **Hex RGB:** The "internet" color format, as in #FF00FF.
- **Linear RGB:** See [gamma correct rendering](http://www.sjbrown.co.uk/2004/05/14/gamma-correct-rendering/).
- **CIE-XYZ:** CIE's standard color space, almost in [0..1].
- **CIE-xyY:** encodes chromacity in x and y and luminance in Y, all in [0..1]
- **CIE-L\*a\*b\*:** A *perceptually uniform* color space, i.e. distances are meaningful. L\* in [0..1] and a\*, b\* almost in [-1..1].
- **CIE-L\*u\*v\*:** Very similar to CIE-L\*a\*b\*, there is [no consensus](http://en.wikipedia.org/wiki/CIELUV#Historical_background) on which one is "better".
- **CIE-L\*C\*h° (HCL):** CIE-L\*a\*b\* space in polar coordinates, i.e. a [*better* HSV](http://vis4.net/blog/posts/avoid-equidistant-hsv-colors/). Oklch is the more modern version of the same idea. H° is in [0..360], C\* almost in [0..1] and L\* as in CIE-L\*a\*b\*.
- **CIE LCh(uv):** Called `LuvLCh` in code, this is a cylindrical transformation of the CIE-L\*u\*v\* color space. Like HCL above: H° is in [0..360], C\* almost in [0..1] and L\* as in CIE-L\*u\*v\*.
- **HSLuv:** The better alternative to HSL, see [here](https://www.hsluv.org/) and [here](https://www.kuon.ch/post/2020-03-08-hsluv/). Hue in [0..360], Saturation and Luminance in [0..1].
- **HPLuv:** A variant of HSLuv. The color space is smoother, but only pastel colors can be included. Because the valid colors are limited, it's easy to get invalid Saturation values way above 1.0, indicating the color can't be represented in HPLuv because it's not pastel.
- **Oklab:** A perceptual color space by Björn Ottosson that improves on CIE-L\*a\*b\* with better perceptual uniformity, especially for blue hues. L in [0..1], a and b roughly in [-0.5..0.5]. See [Oklab](https://bottosson.github.io/posts/oklab/).
- **Oklch:** The cylindrical (polar) representation of Oklab, similar to HCL. L in [0..1], C roughly in [0..0.5], h° in [0..360].
- **Okhsl:** An HSL-like space built on top of Oklab by Björn Ottosson, meant for color pickers. Unlike plain HSL it is perceptually uniform, and saturation is scaled so that 1.0 always lands on the sRGB gamut boundary. Hue in [0..360], Saturation and Lightness in [0..1]. Only covers sRGB, so use `Clamped` first on colors outside it. See [Okhsl and Okhsv](https://bottosson.github.io/posts/colorpicker/).
- **Okhsv:** The HSV-like counterpart of Okhsl, also from Björn Ottosson. Hue in [0..360], Saturation and Value in [0..1]. Like Okhsl, it only covers sRGB.
- **Wide-gamut RGB:** Display P3, Adobe RGB (1998), ProPhoto RGB and Rec. 2020, called `DisplayP3`, `A98Rgb`, `ProPhotoRgb` and `Rec2020` in code. All components in [0..1]. They follow [CSS Color 4](https://www.w3.org/TR/css-color-4/#predefined), so Rec. 2020 uses a 2.4 gamma.
- **CIE-XYZ D50:** CIE-XYZ relative to a D50 white, called `XyzD50` in code.

For the colorspaces where it makes sense (XYZ, Lab, Luv, HCl), the
[D65](http://en.wikipedia.org/wiki/Illuminant_D65) is used as reference white
by default but methods for using your own reference white are provided.

A coordinate being *almost in* a range means that generally it is, but for very
bright colors and depending on the reference white, it might overflow this
range slightly. For example, C\* of #0000ff is 1.338.

Unit-tests are provided.

Nice, but what's it useful for?
-------------------------------

- Converting color spaces. Some people like to do that.
- Blending (interpolating) between colors in a "natural" look by using the right colorspace.
- Generating random colors under some constraints (e.g. colors of the same shade, or shades of one color.)
- Generating gorgeous random palettes with distinct colors of a same temperature.

So which colorspace should I use?
=================================
Generally, use one of the Ok color spaces. They are newer than the CIE ones, and
better at keeping the hue and brightness of a color steady while you change
something else about it. CSS also blends in Oklab by default,
except between legacy sRGB colors such as hex codes.

- **Blending and gradients:** Oklab, or Oklch if you want to go through the hues in between.
- **Picking or adjusting colors:** Oklch. For a fixed lightness L and chroma C, the
  hue angle h° rotates through colors of about the same perceived brightness and intensity.
- **Color pickers and random colors:** Okhsl or Okhsv. They work like HSL and HSV, and
  values in their range give valid sRGB colors, apart from tiny overshoots next to pure blue.
- **Comparing colors:** `DistanceCIEDE2000`, or the faster `DistanceOkLab`, see [below](#comparing-colors).

The CIE spaces are still the right choice when you need to match other software or
data that uses them. Avoid HSL and HSV unless you need speed or compatibility.

How?
====

### Installing
Installing the library is as easy as

```bash
$ go get github.com/lucasb-eyer/go-colorful
```

The package can then be used through an

```go
import "github.com/lucasb-eyer/go-colorful"
```

### Basic usage

Create a beautiful blue color using different source space:

```go
// Any of the following should be the same
c := colorful.Color{0.317647, 0.478431, 0.721569}
c, err := colorful.Hex("#517AB8")
if err != nil {
    log.Fatal(err)
}
c = colorful.Hsv(216.116505, 0.559783, 0.721569)
c = colorful.Xyz(0.190033, 0.191284, 0.480397)
c = colorful.Xyy(0.220529, 0.221981, 0.191284)
c = colorful.Lab(0.508371, 0.042809, -0.370098)
c = colorful.Luv(0.508371, -0.191194, -0.566991)
c = colorful.Hcl(276.597997, 0.372566, 0.508371)
c = colorful.OkLab(0.577227, -0.021391, -0.104452)
c = colorful.OkLch(0.577227, 0.106620, 258.426453)
c = colorful.Okhsl(258.426453, 0.548632, 0.509645)
c = colorful.Okhsv(258.426453, 0.580390, 0.736509)
fmt.Printf("RGB values: %v, %v, %v", c.R, c.G, c.B)
```

And then converting this color back into various color spaces:

```go
hex := c.Hex()
h, s, v := c.Hsv()
x, y, z := c.Xyz()
x, y, Y := c.Xyy()
l, a, b := c.Lab()
l, u, v := c.Luv()
h, C, l := c.Hcl()
l, a, b = c.OkLab()
l, C, h = c.OkLch()
h, s, l = c.Okhsl()
h, s, v = c.Okhsv()
```

Note that, because of Go's unfortunate choice of requiring an initial uppercase,
the name of the functions relating to the xyY space are just off. If you have
any good suggestion, please open an issue. (I don't consider XyY good.)

### The `color.Color` interface
Because a `colorful.Color` implements Go's `color.Color` interface (found in the
`image/color` package), it can be used anywhere that expects a `color.Color`.

Furthermore, you can convert anything that implements the `color.Color` interface
into a `colorful.Color` using the `MakeColor` function:

```go
c, ok := colorful.MakeColor(color.Gray16{12345})
```

**Caveat:** Be aware that this latter conversion (using `MakeColor`) hits a
corner-case when alpha is exactly zero. Because `color.Color` uses pre-multiplied
alpha colors, this means the RGB values are lost (set to 0) and it's impossible
to recover them. In such a case `MakeColor` will return `false` as its second value.

### Comparing colors
In the RGB color space, the Euclidean distance between colors *doesn't* correspond
to visual/perceptual distance. This means that two pairs of colors which have the
same distance in RGB space can look much further apart. This is fixed by the
CIE-L\*a\*b\*, CIE-L\*u\*v\*, CIE-L\*C\*h° and Oklab color spaces.
Thus you should only compare colors in any of these space. `DistanceCIEDE2000` is the
most accurate. `DistanceOkLab` is a faster alternative. It uses the
[ΔEOKr2 formula](https://drafts.csswg.org/css-color-4/#color-difference-OK2r) of CSS Color 4.
(Note that the distance in CIE-L\*a\*b\* and CIE-L\*C\*h° are the same, since it's the same space but in cylindrical coordinates)

![Color distance comparison](doc/colordist/colordist.png)

The two colors shown on the top look much more different than the two shown on
the bottom. Still, in RGB space, their distance is the same.
Here is a little example program which shows the distances between the top two
and bottom two colors in RGB, CIE-L\*a\*b\*, CIE-L\*u\*v\* and Oklab space. You can find it in `doc/colordist/colordist.go`.

```go
package main

import "fmt"
import "github.com/lucasb-eyer/go-colorful"

func main() {
	c1a := colorful.Color{150.0 / 255.0, 10.0 / 255.0, 150.0 / 255.0}
	c1b := colorful.Color{53.0 / 255.0, 10.0 / 255.0, 150.0 / 255.0}
	c2a := colorful.Color{10.0 / 255.0, 150.0 / 255.0, 50.0 / 255.0}
	c2b := colorful.Color{99.9 / 255.0, 150.0 / 255.0, 10.0 / 255.0}

	fmt.Printf("DistanceRgb:       c1: %v\tand c2: %v\n", c1a.DistanceRgb(c1b), c2a.DistanceRgb(c2b))
	fmt.Printf("DistanceLab:       c1: %v\tand c2: %v\n", c1a.DistanceLab(c1b), c2a.DistanceLab(c2b))
	fmt.Printf("DistanceLuv:       c1: %v\tand c2: %v\n", c1a.DistanceLuv(c1b), c2a.DistanceLuv(c2b))
	fmt.Printf("DistanceCIE76:     c1: %v\tand c2: %v\n", c1a.DistanceCIE76(c1b), c2a.DistanceCIE76(c2b))
	fmt.Printf("DistanceCIE94:     c1: %v\tand c2: %v\n", c1a.DistanceCIE94(c1b), c2a.DistanceCIE94(c2b))
	fmt.Printf("DistanceCIEDE2000: c1: %v\tand c2: %v\n", c1a.DistanceCIEDE2000(c1b), c2a.DistanceCIEDE2000(c2b))
	fmt.Printf("DistanceOkLab:     c1: %v\tand c2: %v\n", c1a.DistanceOkLab(c1b), c2a.DistanceOkLab(c2b))
}
```

Running the above program shows that you should always prefer any of the CIE or Oklab distances:

```bash
$ go run colordist.go
DistanceRgb:       c1: 0.3803921568627451	and c2: 0.3858713931171159
DistanceLab:       c1: 0.3204283430472166	and c2: 0.24394983252897426
DistanceLuv:       c1: 0.513335093034525	and c2: 0.2568418675304111
DistanceCIE76:     c1: 0.3204283430472166	and c2: 0.24394983252897426
DistanceCIE94:     c1: 0.19795553724680087	and c2: 0.12205964771343364
DistanceCIEDE2000: c1: 0.17271192433346882	and c2: 0.10664096965523932
DistanceOkLab:     c1: 0.35003631857782985	and c2: 0.10586858162670942
```

It also shows that `DistanceLab` is more formally known as `DistanceCIE76` and
has been superseded by the slightly more accurate, but much more expensive
`DistanceCIE94` and `DistanceCIEDE2000`.

Note that `AlmostEqualRgb` is provided mainly for (unit-)testing purposes. Use
it only if you really know what you're doing. It will eat your cat.

### Blending colors
Blending is highly connected to distance, since it basically "walks through" the
colorspace thus, if the colorspace maps distances well, the walk is "smooth".

Colorful comes with blending functions in RGB, HSV, Oklab, Oklch, and any of the CIE-LAB spaces.
`BlendOkLab` is the best default:

```go
c1, _ := colorful.Hex("#0000ff")
c2, _ := colorful.Hex("#ffffff")
c1.BlendOkLab(c2, 0.5).Hex() // #74a3ff, a light blue
c1.BlendLab(c2, 0.5).Hex()   // #b38bff, which is purple
```

`BlendOkLch` keeps the colors more vivid by going around the hue circle, so other
hues can appear in between.

Here is an example showing you how the blendings (`#fdffcc` to `#242a42`) are done
in the various spaces:

![Blending colors in different spaces.](doc/colorblend/colorblend.png)

What you see is that HSV is really bad: it adds a strong green, which is not present
in the original colors at all! RGB is much better, but it stays light a little
too long. LUV, LAB and Oklab all hit the right lightness and look similar for these
colors. HCL and Oklch go around the hue circle like HSV, so they pass through green
and blue too, but their lightness changes in a linear manner.

While this seems all good, you need to know one thing: When interpolating in any
of the CIE or Ok color spaces, you might get invalid RGB colors, i.e. colors outside
the sRGB gamut! This is important if the starting and ending colors are user-input
or random. An example of where this happens is when blending between `#eeef61` and
`#1e3140`.

You can test whether a color is a valid RGB color by calling the `IsValid` method.
`Hex`, `RGB255` and `RGBA` clamp each component of an invalid color to the valid
range, and `Clamped` does the same but returns a `Color`. Clamping each component
separately can shift the hue of an invalid color a little. In the gradients
below, a white corner marks each block whose color was invalid and is drawn
clamped:

![Invalid RGB colors, marked with a white corner, clamped to the valid range.](doc/colorblend/clamped.png)

The following is the code creating the above two images; it can be found in `doc/colorblend/colorblend.go`.
The row labels are added by `doc/colorblend/label.sh`, which uses ImageMagick.

```go
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"

	"github.com/lucasb-eyer/go-colorful"
)

func main() {
	c1, _ := colorful.Hex("#fdffcc")
	c2, _ := colorful.Hex("#242a42")
	if err := blend(c1, c2, "colorblend.png"); err != nil {
		fmt.Println("Error:", err)
	}

	// These colors give invalid RGB colors in the HCL gradient.
	c1, _ = colorful.Hex("#eeef61")
	c2, _ = colorful.Hex("#1e3140")
	if err := blend(c1, c2, "clamped.png"); err != nil {
		fmt.Println("Error:", err)
	}
}

// blend draws c1 blended into c2 in several color spaces, one per row. Blocks
// with a color outside the sRGB gamut, which draw clamped, get a white corner.
func blend(c1, c2 colorful.Color, filename string) error {
	blocks := 10
	blockw := 40
	img := image.NewRGBA(image.Rect(0, 0, blocks*blockw, 7*40))

	for i := 0; i < blocks; i++ {
		t := float64(i) / float64(blocks-1)
		for row, c := range []colorful.Color{
			c1.BlendHsv(c2, t),
			c1.BlendLuv(c2, t),
			c1.BlendRgb(c2, t),
			c1.BlendLab(c2, t),
			c1.BlendHcl(c2, t),
			c1.BlendOkLab(c2, t),
			c1.BlendOkLch(c2, t),
		} {
			block := image.Rect(i*blockw, row*40, (i+1)*blockw, (row+1)*40)
			draw.Draw(img, block, &image.Uniform{c}, image.Point{}, draw.Src)
			if !c.IsValid() {
				markCorner(img, block)
			}
		}
	}

	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// markCorner draws a white triangle in the top right corner of r.
func markCorner(img *image.RGBA, r image.Rectangle) {
	const size = 12
	for y := 0; y < size; y++ {
		for x := y; x < size; x++ {
			img.Set(r.Max.X-size+x, r.Min.Y+y, color.White)
		}
	}
}
```

#### Generating color gradients
A very common reason to blend colors is creating gradients. There is an example
program in [doc/gradientgen.go](doc/gradientgen/gradientgen.go); it doesn't use any API
which hasn't been used in the previous example code, so I won't bother pasting
the code in here. Just look at that gorgeous gradient it generated in Oklab space:

!["Spectral" colorbrewer gradient in Oklab space.](doc/gradientgen/gradientgen.png)

### Getting random colors
It is sometimes necessary to generate random colors. You could simply do this
on your own by generating colors with random values. By restricting the random
values to a range smaller than [0..1] and using a space such as Okhsl, you can
generate both random shades of a color or random colors of a lightness. These
stay inside sRGB, apart from rare, tiny overshoots next to pure blue:

```go
random_blue := colorful.Okhsl(230.0+rand.Float64()*35.0, 0.2+rand.Float64()*0.8, 0.3+rand.Float64()*0.6)
random_dark := colorful.Okhsl(rand.Float64()*360.0, rand.Float64(), rand.Float64()*0.4)
random_light := colorful.Okhsl(rand.Float64()*360.0, rand.Float64(), 0.6+rand.Float64()*0.4)
```

Since getting random "warm" and "happy" colors is quite a common task, there
are some helper functions:

```go
colorful.WarmColor()
colorful.HappyColor()
colorful.FastWarmColor()
colorful.FastHappyColor()
```

The ones prefixed by `Fast` are faster but less coherent since they use the HSV
space as opposed to the regular ones which use CIE-L\*C\*h° space. The
following picture shows the warm colors in the top two rows and happy colors
in the bottom two rows. Within these, the first is the regular one and the
second is the fast one.

![Warm, fast warm, happy and fast happy random colors, respectively.](doc/colorgens/colorgens.png)

You can see the code used for
generating this picture in `doc/colorgens/colorgens.go`.

### Getting random palettes
As soon as you need to generate more than one random color, you probably want
them to be distinguishable. Playing against an opponent which has almost the
same blue as I do is not fun. This is where random palettes can help.

These palettes are generated using an algorithm which ensures that all colors
on the palette are as distinguishable as possible. Again, there is a `Fast`
method which works in HSV and is less perceptually uniform and a non-`Fast`
method which works in CIE spaces. For more theory on `SoftPalette`, check out
[I want hue](http://tools.medialab.sciences-po.fr/iwanthue/theory.php). Yet
again, there is a `Happy` and a `Warm` version, which do what you expect, but
now there is an additional `Soft` version, which is more configurable: you can
give a constraint on the color space in order to get colors within a certain *feel*.

Let's start with the simple methods first, all they take is the amount of
colors to generate, which could, for example, be the player count. They return
an array of `colorful.Color` objects:

```go
pal1, err1 := colorful.WarmPalette(10)
pal2 := colorful.FastWarmPalette(10)
pal3, err3 := colorful.HappyPalette(10)
pal4 := colorful.FastHappyPalette(10)
pal5, err5 := colorful.SoftPalette(10)
```

Note that the non-fast methods *may* fail if you ask for way too many colors.
Let's move on to the advanced one, namely `SoftPaletteEx`. Besides the color
count, this function takes a `SoftPaletteSettings` object as argument. The
interesting part here is its `CheckColor` member, which is a boolean function
taking three floating points as arguments: `l`, `a` and `b`. This function
should return `true` for colors which lie within the region you want and `false`
otherwise. The other members are `Iterations`, which should be within [5..100]
where higher means slower but more exact palette, and `ManySamples` which you
should set to `true` in case your `CheckColor` constraint rejects a large part
of the color space.

For example, to create a palette of 10 brownish colors, you'd call it like this:

```go
func isbrowny(l, a, b float64) bool {
    h, c, L := colorful.LabToHcl(l, a, b)
    return 10.0 < h && h < 50.0 && 0.1 < c && c < 0.5 && L < 0.5
}
// Since the above function is pretty restrictive, we set ManySamples to true.
brownies, err := colorful.SoftPaletteEx(10, colorful.SoftPaletteSettings{isbrowny, 50, true})
```

The following picture shows the palettes generated by all of these methods
(sourcecode in `doc/palettegens/palettegens.go`), in the order they were presented, i.e.
from top to bottom: `Warm`, `FastWarm`, `Happy`, `FastHappy`, `Soft`,
`SoftEx(isbrowny)`. All of them contain some randomness, so YMMV.

![All example palettes](doc/palettegens/palettegens.png)

Again, the code used for generating the above image is available as [doc/palettegens/palettegens.go](https://github.com/lucasb-eyer/go-colorful/blob/master/doc/palettegens/palettegens.go).

### Sorting colors

Sorting colors is not a well-defined operation.  For example, {dark blue, dark red, light blue, light red} is already sorted if darker colors should precede lighter colors but would need to be re-sorted as {dark red, light red, dark blue, light blue} if longer-wavelength colors should precede shorter-wavelength colors.

Go-Colorful's `Sorted` function orders a list of colors so as to minimize the average distance between adjacent colors.  (`Sorted` does not necessarily find the true minimum, only a reasonably close approximation.)  The following picture, drawn by [doc/colorsort/colorsort.go](https://github.com/lucasb-eyer/go-colorful/blob/master/doc/colorsort/colorsort.go), illustrates `Sorted`'s behavior:

![Sorting colors](doc/colorsort/colorsort.png)

The first row represents the input: a slice of 512 randomly chosen colors.  The second row shows the colors sorted in CIE LCh(uv) space, ordered first by lightness (L), then by hue angle (h), and finally by chroma (C).  Note that distracting pinstripes permeate the colors.  Sorting using *any* color space and *any* ordering of the channels yields a similar pinstriped pattern.  The third row of the image was sorted using Go-Colorful's `Sorted` function.  Although the colors do not appear to be in any particular order, the sequence at least appears smoother than the one sorted by channel.


### Using linear RGB for computations
RGB values are not proportional to the amount of light: `#808080` is about half of
`#ffffff` in value, but only gives off about 22% as much light. In linear RGB they are
proportional, so use it for calculations with light, such as resizing or blurring
images, adding up light sources, or simulating what happens when lights mix. Convert
to linear RGB, calculate, then convert back:

```go
red := colorful.Color{1, 0, 0}
green := colorful.Color{0, 1, 0}

r1, g1, b1 := red.LinearRgb()
r2, g2, b2 := green.LinearRgb()
mix := colorful.LinearRgb((r1+r2)/2, (g1+g2)/2, (b1+b2)/2)

fmt.Println(mix.Hex())                            // #bcbc00
fmt.Println(red.BlendLinearRgb(green, 0.5).Hex()) // #bcbc00, the same in one step
fmt.Println(red.BlendRgb(green, 0.5).Hex())       // #808000, which is too dark
```

For blends that should look even to the eye, such as gradients, use `BlendOkLab` instead.

`FastLinearRgb` exists in both directions too. It is roughly 5x faster and off by at
most 0.04/255, but only works for values in [0..1]. See
[the FAQ](#q-in-a-tight-loop-conversion-to-labluvhcl-are-slooooow) for details.

### Want to use some other reference point?

The `WhiteRef` functions take a reference white and use the Bradford transform
to adapt colors between it and sRGB's D65 white, so white stays white. With
`colorful.D50`, this gives the same L\*a\*b\* as CSS `lab()` and ICC profiles.

```go
c := colorful.LabWhiteRef(0.5, 0.1, -0.2, colorful.D50)
l, a, b := c.LabWhiteRef(colorful.D50)
```

### Reading and writing colors from databases

The type `HexColor` makes it easy to store colors as strings in a database. It
implements the [database/sql.Scanner](https://pkg.go.dev/database/sql#Scanner)
and [database/sql/driver.Valuer](https://pkg.go.dev/database/sql/driver#Valuer)
interfaces which provide automatic type conversion. These methods are not
built on TinyGo or js/wasm.

Example:

```go
var hc HexColor
err := db.QueryRow("SELECT '#ff0000';").Scan(&hc)
// hc == HexColor{R: 1, G: 0, B: 0}; err == nil
```

FAQ
===

### Q: I get all f!@#ed up values! Your library sucks!
A: You probably provided values in the wrong range. For example, RGB values are
expected to reside between 0 and 1, *not* between 0 and 255. Normalize your colors.

### Q: Lab/Luv/HCl seem broken! Your library sucks!
They look like this:

<img height="150" src="https://user-images.githubusercontent.com/3779568/28646900-6548040c-7264-11e7-8f12-81097a97c260.png">

A: You're likely trying to generate and display colors that can't be represented by RGB,
and thus monitors. When you're trying to convert, say, `Hcl(190.0, 1.0, 1.0).RGB255()`,
you're asking for RGB values of `(-209.244  300.678  286.185)`, which clearly don't exist.
(If you just want colors that exist in sRGB, use `Okhsl` or `Okhsv`.)
`RGB255`, `Hex` and `RGBA` clamp these to the nearest valid values, which gives a very
different color than the one you asked for. Older versions wrapped around instead,
which looked like a completely broken gradient. Either use values of colors which
actually exist in RGB, or check them with `IsValid` and live with the consequences
of clamping. It will look something like this:

<img height="150" src="https://user-images.githubusercontent.com/1476029/29596343-9a8c62c6-8771-11e7-9026-b8eb8852cc4a.png">

[Here's an issue going in-depth about this](https://github.com/lucasb-eyer/go-colorful/issues/14),
as well as [my answer](https://github.com/lucasb-eyer/go-colorful/issues/14#issuecomment-324205385),
both with code and pretty pictures. Also note that this was somewhat covered above in the
["Blending colors" section](https://github.com/lucasb-eyer/go-colorful#blending-colors).

### Q: In a tight loop, conversion to Lab/Luv/HCl/... are slooooow!
A: Yes, they are.
This library aims for correctness, readability, and modularity; it wasn't written with speed in mind.
A large part of the slowness comes from these conversions going through `LinearRgb` which uses powers.
`FastLinearRgb` is a fast approximation to `LinearRgb` that uses polynomials.
The approximation is roughly 5x faster and off by at most 0.04/255,
the major caveat being that if the input values are outside the range 0-1, accuracy drops dramatically.
You can use these in your conversions as follows:

```go
col := // Get your color somehow
l, a, b := colorful.XyzToLab(colorful.LinearRgbToXyz(col.FastLinearRgb()))
```

If you need faster versions of `Distance*` and `Blend*` that make use of this fast approximation,
feel free to implement them and open a pull-request, I'll happily accept.

The polynomials are derived by [this script](doc/fast_linear_fit.py).
Here's the error of each approximation:

![approximation quality](doc/approx-quality.png)

More speed could be gained by using SIMD instructions in many places.
You can also get more speed for specific conversions by approximating the full conversion function,
but that is outside the scope of this library.
Thanks to [@ZirconiumX](https://github.com/ZirconiumX) for starting this investigation,
see [issue #18](https://github.com/lucasb-eyer/go-colorful/issues/18) for details.

### Q: Why would `MakeColor` ever fail!?
A: `MakeColor` fails when the alpha channel is zero. In that case, the
conversion is undefined. See [issue 21](https://github.com/lucasb-eyer/go-colorful/issues/21)
as well as the short caveat note in the ["The `color.Color` interface"](README.md#the-colorcolor-interface)
section above.

Who?
====

This library was originally developed by Lucas Beyer, with notable
contributions from Bastien Dejean (@baskerville), Phil Kulak (@pkulak),
Christian Muehlhaeuser (@muesli), Scott Pakin (@spakin), and many others.
See the [contributors list](https://github.com/lucasb-eyer/go-colorful/graphs/contributors) for the full roster.

It is currently maintained by makeworld (@makew0rld).

## License

This repo is under the MIT license, see [LICENSE](LICENSE) for details.
