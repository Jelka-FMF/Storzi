package main

import (
	"io"
	"math/rand/v2"
	"time"
)

func main() {
	lucke, meje, output := NastaviJelko(fps)
	dimenzije := dobiDimenzije(meje)
	ozadje := narediOzadje(lucke, dimenzije)
	for {
		predvajajRun(lucke, dimenzije, ozadje, output)
	}
}

func predvajajRun(lucke Lucke, dimenzije Dimenzije, ozadje []Barva, output io.Writer) {
	barva1, barva2 := izberiBarvi()
	tauTrcenja := paddingTrcenja + rand.Float64()*(1-2*paddingTrcenja)

	predvajajAnimacijo(
		casPotovanja,
		func(t float64) []Barva {
			return izrisiFramePotovanje(lucke, dimenzije, ozadje, barva1, barva2, tauTrcenja, t)
		},
		func(f []Barva) {
			outputtajFrame(f, output)
		},
	)
	tockaTrcenja := trajektorija(dimenzije, tauTrcenja)
	predvajajAnimacijo(
		casEksplozije,
		func(t float64) []Barva {
			return izrisiFrameEksplozija(lucke, dimenzije, ozadje, barva1, barva2, tockaTrcenja, t)
		},
		func(f []Barva) {
			outputtajFrame(f, output)
		},
	)
}

func izberiBarvi() (Barva, Barva) {
	i := rand.IntN(len(izbiraBarv))
	j := rand.IntN(len(izbiraBarv) - 1)
	if j >= i {
		j++
	}
	return izbiraBarv[i], izbiraBarv[j]
}

func predvajajAnimacijo(
	trajanjeSekund float64,
	izrisiFrame func(float64) []Barva,
	outputtajFrame func([]Barva),
) {
	trajanje := time.Duration(trajanjeSekund * float64(time.Second))
	casFramea := time.Second / time.Duration(fps)
	zacetek := time.Now()

	for minilo := time.Duration(0); minilo <= trajanje; minilo = time.Now().Sub(zacetek) {
		tarca := (minilo/casFramea + 1) * casFramea

		t := min(float64(tarca)/float64(trajanje), 1)
		frame := izrisiFrame(t)

		time.Sleep(time.Until(zacetek.Add(tarca)))
		outputtajFrame(frame)
	}
}
