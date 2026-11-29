package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

type Barva struct {
	R, G, B uint8
}

type Tocka struct {
	X, Y, Z float64
}

type Lucke struct {
	Tocke []Tocka
	Ok    []bool
}

type Meje struct {
	Xmin, Xmax,
	Ymin, Ymax,
	Zmin, Zmax float64
}

func NastaviJelko(fps int) (lucke Lucke, meje Meje, output io.Writer) {
	lucke = parsajCsv()
	meje = dobiMeje(lucke)
	output = dobiOutput()

	fmt.Fprintf(
		output,
		`#{"version": 0, "led_count": %d, "fps": %d}`+"\n",
		len(lucke.Tocke),
		fps,
	)
	return
}

func parsajCsv() (l Lucke) {
	path := os.Getenv("JELKA_POSITIONS")
	if path == "" {
		path = "../../data/positions.csv"
	}
	vsebina, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	for _, vrstica := range strings.Split(strings.TrimSpace(string(vsebina)), "\n") {
		polja := strings.Split(vrstica, ",")
		if len(polja) != 4 {
			panic("Neka vrstica csv-ja nima 4 stolpcev")
		}
		id := int(preberiStevilko(polja[0]))
		for len(l.Tocke) <= id {
			l.Tocke, l.Ok = append(l.Tocke, Tocka{}), append(l.Ok, false)
		}
		l.Tocke[id] = Tocka{
			X: preberiStevilko(polja[1]),
			Y: preberiStevilko(polja[2]),
			Z: preberiStevilko(polja[3]),
		}
		l.Ok[id] = true
	}
	return
}

func preberiStevilko(bes string) float64 {
	st, err := strconv.ParseFloat(strings.TrimSpace(bes), 64)
	if err != nil {
		panic(err)
	}
	return st
}

func dobiOutput() io.Writer {
	if path := os.Getenv("STORZ_OUTPUT"); path != "" {
		pipa, err := os.OpenFile(path, os.O_WRONLY, os.ModeNamedPipe)
		if err != nil {
			panic(err)
		}
		return pipa
	}

	return os.Stdout
}

func dobiMeje(lucke Lucke) (m Meje) {
	ip, in := math.Inf(+1), math.Inf(-1)
	m.Xmin, m.Ymin, m.Zmin = ip, ip, ip
	m.Xmax, m.Ymax, m.Zmax = in, in, in

	for i, p := range lucke.Tocke {
		if !lucke.Ok[i] {
			continue
		}
		m.Xmin = min(m.Xmin, p.X)
		m.Ymin = min(m.Ymin, p.Y)
		m.Zmin = min(m.Zmin, p.Z)
		m.Xmax = max(m.Xmax, p.X)
		m.Ymax = max(m.Ymax, p.Y)
		m.Zmax = max(m.Zmax, p.Z)
	}
	return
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
