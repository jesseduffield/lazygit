// Largely inspired by the descriptions in http://lab.medialab.sciences-po.fr/iwanthue/
// but written from scratch.

package colorful

import (
	"fmt"
	"math"
)

// The algorithm works in L*a*b* color space and converts to RGB in the end.
// L* in [0..1], a* in [-1..1] and b* in [-1.1..1], which covers the sRGB gamut.
type lab_t struct {
	L, A, B float64
}

type SoftPaletteSettings struct {
	// A function which can be used to restrict the allowed color-space.
	CheckColor func(l, a, b float64) bool

	// The higher, the better quality but the slower. Usually two figures.
	Iterations int

	// Use up to 160000 or 8000 samples of the L*a*b* space (and thus calls to CheckColor).
	// Set this to true only if your CheckColor shapes the Lab space weirdly.
	ManySamples bool
}

// Yeah, windows-stype Foo, FooEx, screw you golang...
// Uses K-means to cluster the color-space and return the means of the clusters
// as a new palette of distinctive colors. Falls back to K-medoid if the mean
// happens to fall outside of the color-space, which can only happen if you
// specify a CheckColor function.
func SoftPaletteExWithRand(colorsCount int, settings SoftPaletteSettings, rand RandInterface) ([]Color, error) {

	// Checks whether it's a valid RGB and also fulfills the potentially provided constraint.
	check := func(col lab_t) bool {
		c := Lab(col.L, col.A, col.B)
		return c.IsValid() && (settings.CheckColor == nil || settings.CheckColor(col.L, col.A, col.B))
	}

	// Sample the color space. These will be the points k-means is run on.
	// The loops count whole steps, so that values such as l = 1 and a = 0 are exact.
	stepsL := 20
	stepsAB := 10
	if settings.ManySamples {
		stepsL = 100
		stepsAB = 20
	}

	var samples []lab_t
	for il := 0; il <= stepsL; il++ {
		for ia := -stepsAB; ia <= stepsAB; ia++ {
			for ib := -stepsAB * 11 / 10; ib <= stepsAB; ib++ {
				sample := lab_t{
					float64(il) / float64(stepsL),
					float64(ia) / float64(stepsAB),
					float64(ib) / float64(stepsAB),
				}
				if check(sample) {
					samples = append(samples, sample)
				}
			}
		}
	}

	// That would cause some infinite loops down there...
	if len(samples) < colorsCount {
		return nil, fmt.Errorf("palettegen: more colors requested (%v) than samples available (%v). Your requested color count may be wrong, you might want to use many samples or your constraint function makes the valid color space too small", colorsCount, len(samples))
	} else if len(samples) == colorsCount {
		return labs2cols(samples), nil // Oops?
	}

	// We take the initial means out of the samples, so they are in fact medoids.
	// This helps us avoid infinite loops or arbitrary cutoffs with too restrictive constraints.
	means := make([]lab_t, colorsCount)
	for i := 0; i < colorsCount; i++ {
		for means[i] = samples[rand.Intn(len(samples))]; in(means, i, means[i]); means[i] = samples[rand.Intn(len(samples))] {
		}
	}

	clusters := make([]int, len(samples))
	var emptyClusters []int

	// The actual k-means/medoid iterations
	for i := 0; i < settings.Iterations; i++ {
		// Reassigning the samples to clusters, i.e. to their closest mean.
		for isample, sample := range samples {
			mindist := math.Inf(+1)
			for imean, mean := range means {
				dist := lab_dist(sample, mean)
				if dist < mindist {
					mindist = dist
					clusters[isample] = imean
				}
			}
		}

		// Compute new means according to the samples.
		for imean := range means {
			// The new mean is the average of all samples belonging to it.
			nsamples := 0
			newmean := lab_t{0.0, 0.0, 0.0}
			for isample, sample := range samples {
				if clusters[isample] == imean {
					nsamples++
					newmean.L += sample.L
					newmean.A += sample.A
					newmean.B += sample.B
				}
			}
			if nsamples == 0 {
				emptyClusters = append(emptyClusters, imean)
				continue
			}
			newmean.L /= float64(nsamples)
			newmean.A /= float64(nsamples)
			newmean.B /= float64(nsamples)
			if check(newmean) {
				means[imean] = newmean
				continue
			}

			// Use the sample in this cluster closest to its centroid.
			mindist := math.Inf(+1)
			for isample, sample := range samples {
				if clusters[isample] == imean {
					if dist := lab_dist(sample, newmean); dist < mindist {
						mindist = dist
						means[imean] = sample
					}
				}
			}
		}

		// Reseed empty clusters once the new means are known.
		for _, imean := range emptyClusters {
			for {
				sample := samples[rand.Intn(len(samples))]
				if !in(means, len(means), sample) {
					means[imean] = sample
					break
				}
			}
		}
		emptyClusters = emptyClusters[:0]
	}
	return labs2cols(means), nil
}

func SoftPaletteEx(colorsCount int, settings SoftPaletteSettings) ([]Color, error) {
	return SoftPaletteExWithRand(colorsCount, settings, getDefaultGlobalRand())
}

// A wrapper which uses common parameters.
func SoftPaletteWithRand(colorsCount int, rand RandInterface) ([]Color, error) {
	return SoftPaletteExWithRand(colorsCount, SoftPaletteSettings{nil, 50, false}, rand)
}

func SoftPalette(colorsCount int) ([]Color, error) {
	return SoftPaletteWithRand(colorsCount, getDefaultGlobalRand())
}

// LAB_DELTA was the tolerance for comparing colors in the palette generator.
//
// Deprecated: LAB_DELTA is no longer used and will be removed in v2.
const LAB_DELTA = 1e-6

func in(haystack []lab_t, upto int, needle lab_t) bool {
	for i := 0; i < upto && i < len(haystack); i++ {
		if haystack[i] == needle {
			return true
		}
	}
	return false
}

// That's faster than using colorful's DistanceLab since we would have to
// convert back and forth for that. Here is no conversion.
func lab_dist(lab1, lab2 lab_t) float64 {
	return math.Sqrt(sq(lab1.L-lab2.L) + sq(lab1.A-lab2.A) + sq(lab1.B-lab2.B))
}

func labs2cols(labs []lab_t) (cols []Color) {
	cols = make([]Color, len(labs))
	for k, v := range labs {
		cols[k] = Lab(v.L, v.A, v.B)
	}
	return cols
}
