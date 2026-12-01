package main

const (
	fps           = 60
	casPotovanja  = 4 // sekund
	casEksplozije = 1 // sekund

	nObratov                  = 7
	paddingTrcenja            = 0.25 // delež trajektorije
	normalizacijaTrajektorije = 1.6

	// kako hitro pada svetlost v odvisnosti od 1-r/r0
	temnenjeKrogel     = 2
	temnenjeEksplozije = 2

	// barve
	praznoR, praznoG, praznoB = 0, 0, 0
	// praznoR, praznoG, praznoB = 40, 40, 40 // za debug
	ozadjeR, ozadjeG, ozadjeB = 255, 255, 255

	// naslednje enote so v deležu r-ja jelke
	rTrajektorije      = 0.9
	rKrogel            = 0.45
	velikostEksplozije = 5
	lupinaEksplozije   = 0.45

	notranjiStozec = 0.5

	zamikDna  = 0.3
	zamikVrha = 0.1
)

var izbiraBarv = [...]Barva{
	{255, 0, 0},
	{0, 255, 0},
	{0, 0, 255},
	{255, 255, 0},
	{255, 0, 255},
	{0, 255, 255},
	{255, 175, 0},
	{175, 0, 255},
}

func main() {
	lucke, meje, output := NastaviJelko(fps)
	dimenzije := dobiDimenzije(meje)
	ozadje := narediOzadje(lucke, dimenzije)
	for {
		predvajajRun(lucke, dimenzije, ozadje, output)
	}
}
