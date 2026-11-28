package main

import (
	"math"
	"math/rand/v2"
	"slices"
)

func razdalja(a Tocka, b Tocka) float64 {
	dx, dy, dz := a.x-b.x, a.y-b.y, a.z-b.z
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

func trajektorija(d Dimenzije, tau float64) Tocka {
	// tau je med 0 in 1, gre od spodaj navzgor
	// treba ga je še normalizirat, ker je zgoraj manjši r in posledično manjša hitrost
	// koeficient normalizacijaTrajektorije dobimo empirično (kaj dobro zgleda)
	tau = math.Pow(tau, normalizacijaTrajektorije)

	phi := nObratov * 2 * math.Pi * tau
	r := d.r * rTrajektorije * (1 - tau)
	z := tau * d.h
	x := r * math.Cos(phi)
	y := r * math.Sin(phi)
	return Tocka{d.dno.x + x, d.dno.y + y, d.dno.z + z}
}

func narediOzadje(lucke Lucke, d Dimenzije) []Barva {
	barvaOzadja := Barva{ozadjeR, ozadjeG, ozadjeB}
	prazno := Barva{praznoR, praznoG, praznoB}

	ozadje := make([]Barva, len(lucke.tocke))
	for i, tocka := range lucke.tocke {
		if !lucke.ok[i] {
			ozadje[i] = prazno
			continue
		}
		xp, yp, zp := tocka.x-d.dno.x, tocka.y-d.dno.y, tocka.z-d.dno.z
		r := math.Sqrt(xp*xp + yp*yp)

		rMax := d.r*(1-zp/d.h) - notranjiStozec*d.r
		if r <= rMax {
			ozadje[i] = barvaOzadja
		} else {
			ozadje[i] = prazno
		}
	}
	return ozadje
}

func izrisiFramePotovanje(
	lucke Lucke,
	dimenzije Dimenzije,
	ozadje []Barva,
	barva1, barva2 Barva,
	tauTrcenja float64,
	t float64, // delež končanja animacije
) []Barva {
	t = math.Pow(t, pospesekDelcev) // da občutek pospeševanja
	rK := dimenzije.r * rKrogel

	tau1 := tauTrcenja * t
	tau2 := 1 - (1-tauTrcenja)*t
	poz1 := trajektorija(dimenzije, tau1)
	poz2 := trajektorija(dimenzije, tau2)

	buffer := slices.Clone(ozadje)
	for i, tocka := range lucke.tocke {
		if !lucke.ok[i] {
			continue
		}
		r1 := razdalja(poz1, tocka)
		r2 := razdalja(poz2, tocka)
		switch {
		case r1 <= rK && r2 <= rK:
			if rand.Uint32()&1 == 1 { // ko se krogli prekrivata, izbere barvo naključne krogle
				buffer[i] = barva1
			} else {
				buffer[i] = barva2
			}
		case r1 <= rK:
			buffer[i] = dimmajBarvo(barva1, 1-math.Pow(r1/rK, potencaPadanjaKrogel))
		case r2 <= rK:
			buffer[i] = dimmajBarvo(barva2, 1-math.Pow(r2/rK, potencaPadanjaKrogel))
		}
	}
	return buffer
}

func izrisiFrameEksplozija(
	lucke Lucke,
	dimenzije Dimenzije,
	ozadje []Barva,
	barva1, barva2 Barva,
	tockaTrcenja Tocka,
	t float64,
) []Barva {
	rK := dimenzije.r * rKrogel
	lupinaEksplozije := lupinaEksplozije * dimenzije.r
	rEksplozije := rK + (dimenzije.r-rK)*t*velikostEksplozije

	buffer := slices.Clone(ozadje)
	for i, tocka := range lucke.tocke {
		if !lucke.ok[i] {
			continue
		}
		r := razdalja(tockaTrcenja, tocka)
		dr := math.Abs(r - rEksplozije)
		if dr > lupinaEksplozije {
			continue
		}
		var barva Barva
		if rand.Uint32()&1 == 1 { // Možna optimizacija: reusam rand.Uint64 za 63 boolov + guard
			barva = barva1
		} else {
			barva = barva2
		}
		buffer[i] = dimmajBarvo(barva, 1-math.Pow(dr/lupinaEksplozije, potencaPadanjaEksplozije))
	}
	return buffer
}

func dimmajBarvo(b Barva, svetlost float64) Barva {
	// možna optimizacija: fixed point integer math
	return Barva{
		uint8(float64(b.r) * svetlost),
		uint8(float64(b.g) * svetlost),
		uint8(float64(b.b) * svetlost),
	}
}
