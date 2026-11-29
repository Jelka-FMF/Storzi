package main

import (
	"fmt"
)

const (
	fps           = 60
	casPotovanja  = 6 // sekund
	casEksplozije = 2

	nObratov       = 12
	paddingTrcenja = 0.3 // delež trajektorije

	rTrajektorije      = 0.85 // enote so delež r-ja jelke
	rKrogel            = 0.3
	velikostEksplozije = 6
	lupinaEksplozije   = 0.3

	notranjiStozec = 0.2
	dvigDna        = 0.2

	potencaPadanjaKrogel     = 3 // kako hitro pada svetlost v odvisnosti od r
	potencaPadanjaEksplozije = 3

	praznoR, praznoG, praznoB = 0, 0, 0
	// praznoR, praznoG, praznoB = 20, 20, 20
	ozadjeR, ozadjeG, ozadjeB = 0, 100, 150

	normalizacijaTrajektorije = 1.6
	pospesekDelcev            = 2
)

var izbiraBarv = [...]Barva{
	{255, 0, 0},
	{0, 255, 0},
	{0, 0, 255},
	{255, 255, 0},
	{255, 0, 255},
	{0, 255, 255},
	{255, 255, 255},
	{255, 175, 0},
	{175, 0, 255},
}

func main() {
	lucke := parsajCsv()
	meje := dobiMeje(lucke)
    output := dobiOutput()

	fmt.Fprintf(
        output,
		`#{"version": 0, "led_count": %d, "fps": %d}`+"\n",
		len(lucke.tocke),
        fps,
	)

	dimenzije := dobiDimenzije(meje)
	ozadje := narediOzadje(lucke, dimenzije)
	for {
		predvajajRun(lucke, dimenzije, ozadje, output)
	}
}

type Barva struct {
	r, g, b uint8
}

type Tocka struct {
	x, y, z float64
}

type Lucke struct {
	tocke []Tocka
	ok    []bool
}

type Meje struct {
	xmin, xmax,
	ymin, ymax,
	zmin, zmax float64
}

type Dimenzije struct {
	dno  Tocka
	h, r float64
}
