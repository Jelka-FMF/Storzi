IMAGE     := jelka-hs
POSITIONS := $(abspath ../../data/positions.csv)

.DEFAULT_GOAL := run

.PHONY: build run clean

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
