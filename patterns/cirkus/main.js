import { initializeJelka } from 'jelka'
import { basic, colors, lights, shapes } from 'jelka/interface'

initializeJelka()

let ROTACIJA_1 = 0
let ROTACIJA_2 = 0
let ROTACIJA = 0

basic.onFrame(function (frameNumber, timeSinceStart) {
  for (let index = 0; index < 4; index++) {
    lights.setLights(shapes.plane(0, 0, 50, 0, ROTACIJA_1, 10), colors.cmykColor(0, 100, 0, 0))
    lights.setLights(shapes.plane(0, 0, 50, 120, ROTACIJA_2, 10), colors.cmykColor(100, 0, 0, 0))
    lights.setLights(shapes.plane(0, 0, 50, ROTACIJA, 0, 10), colors.rgbColor(0, 0, 255))
    ROTACIJA_2 += 1
    ROTACIJA += 1
    ROTACIJA_1 += 1
  }
})
