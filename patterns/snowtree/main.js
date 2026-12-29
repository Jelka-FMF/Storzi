import { initializeJelka } from 'jelka'
import { basic, colors, lights, shapes } from 'jelka/interface'

function randint(min, max) {
  return Math.floor(Math.random() * (max - min + 1) + min)
}

initializeJelka()

let zzzz = 0
let yyy = 0
let xxx = 0

let ZZZ = 100
let r1 = 255
let z1 = 0
let m1 = 0

basic.setFrameRate(2)

basic.onFrame(function (frameNumber, timeSinceStart) {
  if (frameNumber < 11) {
    lights.setLights(shapes.plane(0, 0, ZZZ, 0, 90, 10), colors.rgbColor(r1, z1, m1))
    ZZZ += -10
    r1 += -25
    z1 += -25
    m1 += -25
    if (frameNumber == 10) {
      ZZZ = 25
      lights.setLights(lights.getLights(), colors.rgbColor(0, 155, 0))
    }
  } else {
    if (frameNumber % 2 == 1) {
      lights.setLights(shapes.plane(0, 0, ZZZ, 0, 60, 5), colors.rgbColor(255, 255, 0))
    } else {
      lights.setLights(shapes.plane(0, 0, ZZZ, 0, -60, 5), colors.rgbColor(255, 255, 0))
      ZZZ += 25
    }
    if (ZZZ > 100) {
      xxx = randint(-20, 20)
      yyy = randint(-20, 20)
      zzzz = randint(0, 100)
      lights.setLights(shapes.ball(xxx, yyy, zzzz, 7), colors.rgbColor(175, 0, 0))
    }
  }
})
