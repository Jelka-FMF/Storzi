package main

import (
	"math"
	"os"
    "io"
	"strconv"
	"strings"
)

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
			panic("Neka vrstica nima 4 stolpcev")
		}

		id := int(preberiStevilko(polja[0]))
		for len(l.tocke) <= id {
			l.tocke, l.ok = append(l.tocke, Tocka{}), append(l.ok, false)
		}
		l.tocke[id] = Tocka{
			x: preberiStevilko(polja[1]),
			y: preberiStevilko(polja[2]),
			z: preberiStevilko(polja[3]),
		}
		l.ok[id] = true
	}

	return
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

func preberiStevilko(bes string) float64 {
	st, err := strconv.ParseFloat(strings.TrimSpace(bes), 64)
	if err != nil {
		panic(err)
	}
	return st
}

func dobiMeje(lucke Lucke) (m Meje) {
	ip, in := math.Inf(+1), math.Inf(-1)
	m.xmin, m.ymin, m.zmin = ip, ip, ip
	m.xmax, m.ymax, m.zmax = in, in, in

	for i, p := range lucke.tocke {
		if !lucke.ok[i] {
			continue
		}
		m.xmin = min(m.xmin, p.x)
		m.ymin = min(m.ymin, p.y)
		m.zmin = min(m.zmin, p.z)
		m.xmax = max(m.xmax, p.x)
		m.ymax = max(m.ymax, p.y)
		m.zmax = max(m.zmax, p.z)
	}
	return
}

func dobiDimenzije(m Meje) (d Dimenzije) {
	d.r = min(m.xmax-m.xmin, m.ymax-m.ymin) / 2
	d.h = m.zmax - m.zmin
	d.dno = Tocka{(m.xmax + m.xmin) / 2, (m.ymax + m.ymin) / 2, m.zmin}

	d.dno.z += dvigDna * d.r
	d.h -= dvigDna * d.r
	return
}
