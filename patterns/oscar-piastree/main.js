import { initializeJelka } from 'jelka'
import { basic, colors, lights, shapes } from 'jelka/interface'

function idiv(x, y) {
  return ((x | 0) / (y | 0)) | 0
}

initializeJelka()

basic.setFrameRate(20)

let ZZZ = 100
let r1 = 250
let z1 = 130
let m1 = 65

basic.onFrame(function (frameNumber, timeSinceStart) {
  if (frameNumber % 200 == 0) {
    ZZZ = 100
    r1 = 250
    z1 = 130
    m1 = 65
  } else {
    if (idiv(frameNumber, 100) % 2 == 0) {
      lights.setLights(shapes.plane(0, 0, ZZZ, 0, 90, 1), colors.rgbColor(r1, z1, m1))
      ZZZ += -1
      r1 += -2.5
      z1 += -1.3
      m1 += -0.65
    } else {
      lights.setLights(shapes.plane(0, 0, ZZZ, 0, 90, 1), colors.rgbColor(r1, z1, m1))
      ZZZ += 1
      m1 += 2.5
    }
  }
})
