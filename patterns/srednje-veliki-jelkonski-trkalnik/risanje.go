package main

import (
	"math"
	"math/rand/v2"
	"slices"
)

type Dimenzije struct {
	Dno  Tocka
	H, R float64
}

func dobiDimenzije(m Meje) (dim Dimenzije) {
	dim.R = min(m.Xmax-m.Xmin, m.Ymax-m.Ymin) / 2
	dim.H = m.Zmax - m.Zmin
	dim.Dno = Tocka{(m.Xmax + m.Xmin) / 2, (m.Ymax + m.Ymin) / 2, m.Zmin}

	dim.Dno.Z += dim.R * zamikDna
	dim.H -= dim.R * (zamikDna + zamikVrha)
	return
}

func razdalja(a Tocka, b Tocka) float64 {
	dx, dy, dz := a.X-b.X, a.Y-b.Y, a.Z-b.Z
	// možna optimizacija: returnam kvadrat razdalje in to upoštevam v callerju, da se izognem nepotrebnemu korenjenju
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

func trajektorija(dim Dimenzije, tau float64) Tocka {
	// tau je med 0 in 1, gre od spodaj navzgor
	// treba ga je še normalizirat, ker je zgoraj manjši r in posledično manjša hitrost
	// koeficient normalizacijaTrajektorije dobimo empirično (kaj dobro zgleda)
	tau = math.Pow(tau, normalizacijaTrajektorije)

	phi := nObratov * 2 * math.Pi * tau
	r := dim.R * rTrajektorije * (1 - tau)
	z := tau * dim.H
	x := r * math.Cos(phi)
	y := r * math.Sin(phi)
	return Tocka{dim.Dno.X + x, dim.Dno.Y + y, dim.Dno.Z + z}
}

func narediOzadje(lucke Lucke, dim Dimenzije) []Barva {
	barvaOzadja := Barva{ozadjeR, ozadjeG, ozadjeB}
	prazno := Barva{praznoR, praznoG, praznoB}

	ozadje := make([]Barva, len(lucke.Tocke))
	for i, tocka := range lucke.Tocke {
		if !lucke.Ok[i] {
			ozadje[i] = prazno
			continue
		}

		xp, yp, zp := tocka.X-dim.Dno.X, tocka.Y-dim.Dno.Y, tocka.Z-dim.Dno.Z
		r := math.Sqrt(xp*xp + yp*yp)
		rMax := dim.R * (1 - zp/dim.H) * notranjiStozec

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
	dim Dimenzije,
	ozadje []Barva,
	barva1, barva2 Barva,
	tauTrcenja float64,
	del float64, // delež končanja animacije
) []Barva {
	del = del * del // pospešek s=a t^2
	rK := dim.R * rKrogel

	tau1 := tauTrcenja * del
	tau2 := 1 - (1-tauTrcenja)*del
	poz1 := trajektorija(dim, tau1)
	poz2 := trajektorija(dim, tau2)

	buffer := slices.Clone(ozadje)
	for i, tocka := range lucke.Tocke {
		if !lucke.Ok[i] {
			continue
		}
		r1 := razdalja(poz1, tocka)
		r2 := razdalja(poz2, tocka)
		switch {
		case r1 <= rK && r2 <= rK:
			// ko se krogli prekrivata, izbere barvo naključne krogle
			if rand.Uint32()&1 == 1 {
				buffer[i] = barva1
			} else {
				buffer[i] = barva2
			}
		case r1 <= rK:
			buffer[i] = potemniBarvo(barva1, 1-math.Pow(r1/rK, temnenjeKrogel))
		case r2 <= rK:
			buffer[i] = potemniBarvo(barva2, 1-math.Pow(r2/rK, temnenjeKrogel))
		}
	}
	return buffer
}

func izrisiFrameEksplozija(
	lucke Lucke,
	dim Dimenzije,
	ozadje []Barva,
	barva1, barva2 Barva,
	tockaTrcenja Tocka,
	del float64,
) []Barva {
	rK := dim.R * rKrogel
	lupinaEksplozije := dim.R * lupinaEksplozije
	rEksplozije := rK + (dim.R-rK)*velikostEksplozije*del

	buffer := slices.Clone(ozadje)
	for i, tocka := range lucke.Tocke {
		if !lucke.Ok[i] {
			continue
		}
		r := razdalja(tockaTrcenja, tocka)
		dr := math.Abs(r - rEksplozije)
		if dr > lupinaEksplozije {
			continue
		}
		var barva Barva
		// možna optimizacija: reusam rand.Uint64 za 63 boolov + guard
		if rand.Uint32()&1 == 1 {
			barva = barva1
		} else {
			barva = barva2
		}
		buffer[i] = potemniBarvo(barva, 1-math.Pow(dr/lupinaEksplozije, temnenjeEksplozije))
	}
	return buffer
}

func potemniBarvo(b Barva, svetlost float64) Barva {
	// možna optimizacija: fixed point integer math
	return Barva{
		uint8(float64(b.R) * svetlost),
		uint8(float64(b.G) * svetlost),
		uint8(float64(b.B) * svetlost),
	}
}
