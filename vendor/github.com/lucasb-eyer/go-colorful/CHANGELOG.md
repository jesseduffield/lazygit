# Changelog
All notable changes to this project will be documented in this file.

This project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

The format of this file is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
but only releases after v1.0.3 properly adhere to it.

## [Unreleased]

## [1.5.0] - 2026-12-21
### Added
- Constructors and decomposers for the `Okhsl` and `Okhsv` color spaces (#56)
- `DistanceOkLab`, using the ΔEOKr2 formula of CSS Color 4
### Changed
- `BlendHcl` and `BlendOkLch` no longer clamp their result, matching the other blend functions. Use `IsValid` and `Clamped` to handle colors outside the sRGB gamut.
- Only the two most recent major Go releases are supported.
- `Rec2020` colors now use a 2.4 gamma instead of the BT.2020 camera curve, following a change in CSS Color 4. This changes all Rec2020 values except 0 and 1. For example, `Rec2020(0.5, 0.5, 0.5)` is now `#787878` instead of `#8b8b8b`.
- `IsValid` now allows for rounding error of up to 1e-12, so blends and conversions of valid colors stay valid.
- `HexColor.Value` now has a value receiver, so a `HexColor` can be passed to `database/sql` without a pointer (#95).
- `HexColor.Scan` now also accepts `[]byte` (#96).
- `AlmostEqualRgb` now requires each channel to be within 1/255. Before, it compared the sum of the differences with 3/255, so one channel could be off by almost 3/255.
- `Hsv` and `Hsl` now accept any hue and wrap it around. Before, `Hsv` returned a gray or black for hues outside [0..360).
### Deprecated
- `LAB_DELTA`, which is no longer used (#97).
### Removed
- `HexColor`'s `Scan` and `Value` methods on TinyGo and js/wasm, to avoid importing `database/sql/driver` there (#100).
### Fixed
- OkLab and OkLch conversions now use the CSS Color 4 matrices, which shifts values by up to about 0.0001. White and grays now have zero chroma (#88).
- `XyzD50`, `D50ToD65` and `D65ToD50` now use the current CSS Color 4 matrices, which shifts values very slightly.
- Blends between opposite hues now give the same midpoint in both directions, as in CSS Color 4. Before, red to cyan in HSV passed through purple, but cyan to red through green.
- `MakeColor` no longer rounds down translucent colors. Before, some were one 8-bit step too dark.
- Colors that are gray up to a small loss of precision now have saturation 0 in HSL, HSV, HSLuv, HPLuv, Okhsl and Okhsv. Before, it could be any value for near-whites and near-blacks.
- The soft palette generator now also samples black, white and the most saturated blues.
- `SoftPaletteEx` with a `CheckColor` constraint now moves a mean whose average falls outside the constraint to the closest sample in its cluster, and reseeds empty clusters. Before, both were silently skipped and the mean stayed where it was (#97).
- `D65` and `D50` now use the CSS Color 4 / sRGB chromaticities, matching the sRGB and Bradford matrices. Grays now have zero chroma in Lab, Luv, Hcl and LuvLCh, and all Lab/Luv values shift slightly.
- The `Color` `LabWhiteRef`, `LuvWhiteRef`, `HclWhiteRef` and `LuvLChWhiteRef` methods and constructors now apply Bradford chromatic adaptation between D65 and the given white. Previously they did not, so for example white was bluish in `LabWhiteRef(D50)`. Results with D50 now match CSS `lab()`.
- `Hcl` and `LuvLCh` no longer return hue 0 for colors at 45°, 90°, 225° or 270° (#91). Grays now always have hue 0 in `Hcl`, `LuvLCh` and `OkLch`. Before, `OkLch` gave grays an arbitrary hue.
- `BlendLuvLCh` now keeps the other color's hue when blending with a gray, like `BlendHcl` and `BlendOkLch` already did. Before, it swept through hue 0, so white to blue passed through pink.
- `FastLinearRgb` (both the method and the constructor) is now exact near black and off by at most 0.04/255 elsewhere, down from 1.24/255.
- `Hex`, `RGB255` and `RGBA` now clamp components outside [0..1]. Before, they wrapped around, so for example a blue of 1.008 became `01`, and `RGBA` could return values above 0xffff.
- `Color.Hsv` and `Color.Hsl` no longer return a hue of exactly 360 for some reds. Before, `Hsv` turned those into black or gray.
- `BlendHsv` now ignores the hue of grays that lost a little precision, for example from a Lab conversion. `BlendHcl`, `BlendLuvLCh` and `BlendOkLch` now use the CSS Color 4 cutoffs for this.
- `DistanceCIE94` no longer returns NaN for some nearly identical colors.
- `DistanceHSLuv` and `DistanceHPLuv` now use the shorter way around the hue circle. Before, similar reds on either side of hue 0 were far apart.
- `DistanceHSLuv` and `DistanceHPLuv` now scale the hue difference by saturation, which changes most distances. Before, nearly identical grays could be far apart.
- Negative RGB components, from colors outside the gamut, now mirror the sRGB and ProPhoto transfer functions as in CSS Color 4. Before, for example, `DisplayP3(0, 1, 0)` had a red of -2.91 instead of -0.51.
- `ProPhotoRgb` conversions now use the current CSS Color 4 matrices, which shifts values very slightly.
- `Sorted` now always returns the same order for the same input.

## [1.4.1] - 2026-08-02
### Fixed
- Corrected `D50ToD65` to use the CSS Color 4 matrix inverse of `D65ToD50` (#85).

## [1.4.0] - 2026-03-28
### Added
- Constructors, decomposers, and blend functions for the CSS Color Level 4 wide-gamut RGB color spaces `DisplayP3`, `A98Rgb`, `ProPhotoRgb`, and `Rec2020` (#81)
- `XyzD50`, `Color.XyzD50`, `D50ToD65`, and `D65ToD50` for working with D50-based color spaces (#81)
- `HexColor` now implements `fmt.Stringer`

## [1.3.0] - 2025-09-08
### Added
- `BlendLinearRgb` (#50)
- `DistanceRiemersma` (#52)
- Introduce a function for sorting colors (#57)
- YAML marshal/unmarshal support (#63)
- Add support for OkLab and OkLch (#66)
- Functions that use randomness now support specifying a custom source (#73)
- Functions BlendOkLab and BlendOkLch (#70)

## Changed
- `Hex()` parsing is much faster (#78). However, it doesn't tolerate hex codes with alpha anymore (previously ignoring the alpha was unintentional).

### Fixed
- Fix bug when doing HSV/HCL blending between a gray color and non-gray color (#60)
- Docs for HSV/HSL were updated to note that hue 360 is not allowed (#71)

### Deprecated
- `DistanceLinearRGB` is deprecated for the name `DistanceLinearRgb` which is more in-line with the rest of the library


## [1.2.0] - 2021-01-27
This is the same as the v1.1.0 tag.

### Added
- HSLuv and HPLuv color spaces (#41, #51)
- CIE LCh(uv) color space, called `LuvLCh` in code (#51)
- JSON and envconfig serialization support for `HexColor` (#42)
- `DistanceLinearRGB` (#53)

### Fixed
- RGB to/from XYZ conversion is more accurate (#51)
- A bug in `XYZToLuvWhiteRef` that only applied to very small values was fixed (#51)
- `BlendHCL` output is clamped so that it's not invalid (#46)
- Properly documented `DistanceCIE76` (#40)
- Some small godoc fixes


## [1.0.3] - 2019-11-11
- Remove SQLMock dependency


## [1.0.2] - 2019-04-07
- Fixes SQLMock dependency


## [1.0.1] - 2019-03-24
- Adds support for Go Modules


## [1.0.0] - 2018-05-26
- API Breaking change in `MakeColor`: instead of `panic`ing when alpha is zero, it now returns a secondary, boolean return value indicating success. See [the color.Color interface](#the-colorcolor-interface) section and [this FAQ entry](#q-why-would-makecolor-ever-fail) for details.


## [0.9.0] - 2018-05-26
- Initial version number after having ignored versioning for a long time :)
