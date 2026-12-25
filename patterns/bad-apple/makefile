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

# --- video pipeline -------------------------------------------------------
SRC   ?= bad_apple.mp4
COLS  ?= 24
ROWS  ?= 40
ZOOM  ?= 10
FRAME ?= 100
# horizontal crop offset in source pixels; default is centered
CROPX ?= (iw-ow)/2
# source frame rate, read from the mp4 (a fraction like 30/1 is fine for ffmpeg)
FPS   ?= $(shell ffprobe -v error -select_streams v:0 \
           -show_entries stream=avg_frame_rate -of csv=p=0 $(SRC))

.PHONY: fps preview frame clean-video

# print the source fps and frame count, to copy into main.hs
fps:
	@ffprobe -v error -select_streams v:0 \
	  -show_entries stream=avg_frame_rate,nb_frames -of default=nw=1 $(SRC)

# mp4 -> headerless 8-bit gray frames, COLS*ROWS bytes each, row-major
frames.raw: $(SRC)
	ffmpeg -y -i $< \
	  -vf "crop=ih*$(COLS)/$(ROWS):ih:$(CROPX):0,scale=$(COLS):$(ROWS):flags=area,format=gray" \
	  -fps_mode passthrough -f rawvideo -pix_fmt gray $@

# frames.raw -> enlarged mp4 to eyeball the crop
preview.mp4: frames.raw
	ffmpeg -y -f rawvideo -pix_fmt gray -s $(COLS)x$(ROWS) -framerate $(FPS) -i $< \
	  -vf "scale=$$(($(COLS)*$(ZOOM))):$$(($(ROWS)*$(ZOOM))):flags=neighbor,format=yuv420p" \
	  -c:v libx264 -crf 18 $@

preview: preview.mp4
	open preview.mp4

# dump frame N of frames.raw as an image:  make frame FRAME=250
frame: frames.raw
	dd if=frames.raw bs=$$(($(COLS)*$(ROWS))) skip=$(FRAME) count=1 2>/dev/null | \
	  ffmpeg -y -f rawvideo -pix_fmt gray -s $(COLS)x$(ROWS) -i - \
	  -vf scale=$$(($(COLS)*$(ZOOM))):$$(($(ROWS)*$(ZOOM))):flags=neighbor \
	  -frames:v 1 -update 1 check.png
	open check.png

clean-video:
	rm -f frames.raw preview.mp4 check.png
