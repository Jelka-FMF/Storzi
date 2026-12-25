IMAGE     := jelka-hs
POSITIONS := $(abspath ../../data/positions.csv)
export JELKA_POSITIONS := $(POSITIONS)


.DEFAULT_GOAL := local

.PHONY: build run clean

local:
	runghc main.hs

build:
	docker build -t $(IMAGE) .

run: build
	jelkasim --positions $(POSITIONS) -- \
	  docker run --rm \
	    -v "$(POSITIONS):/positions.csv:ro" \
	    -e JELKA_POSITIONS=/positions.csv \
	    $(IMAGE) pattern

clean:
	-docker rmi $(IMAGE)
