package main

import (
	"io"
	"math/rand/v2"
	"time"
)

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

const hexCrke = "0123456789abcdef"

var outBuf []byte // globalna spremenljivka, zato da ni treba vsakič allocateat

func outputtajFrame(frame []Barva, output io.Writer) {
	n := len(frame)*6 + 2
	if cap(outBuf) < n {
		outBuf = make([]byte, n)
	}
	buf := outBuf[:n]

	i := 1
	for _, b := range frame {
		s := buf[i : i+6 : i+6]
		s[0] = hexCrke[b.R>>4]
		s[1] = hexCrke[b.R&0x0f]
		s[2] = hexCrke[b.G>>4]
		s[3] = hexCrke[b.G&0x0f]
		s[4] = hexCrke[b.B>>4]
		s[5] = hexCrke[b.B&0x0f]
		i += 6
	}

	buf[0] = '#'
	buf[i] = '\n'

	output.Write(buf)
}
