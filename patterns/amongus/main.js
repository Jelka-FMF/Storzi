import { initializeJelka } from 'jelka'
import { basic, colors, lights, shapes } from 'jelka/interface'

function randint(min, max) {
  return Math.floor(Math.random() * (max - min + 1) + min)
}

initializeJelka()

let indeks = 0
let št = 0
let rand1 = 0
let rand2 = 0
let rand3 = 0

basic.onFrame(function (frameNumber, timeSinceStart) {
  indeks = frameNumber % 180
  if (indeks == 0) {
    št = 0
    rand1 = randint(20, 200)
    rand2 = randint(20, 200)
    rand3 = randint(20, 200)
  }
  if (indeks <= 60) {
    lights.setLights(shapes.plane(0, 50, 0, 0, 0, št * 2), colors.rgbColor(rand1, rand2, rand3))
    št += 1
    if (indeks == 60) {
      št = 0
    }
  } else {
    if (indeks <= 120) {
      lights.setLights(shapes.plane(0, 0, 50, 0, 90, št * 2), colors.rgbColor(rand3, rand1, rand2))
      št += 1
      if (indeks == 120) {
        št = 0
      }
    } else {
      if (indeks <= 180) {
        lights.setLights(
          shapes.plane(0, 0, 50, 90, 0, št * 2),
          colors.rgbColor(rand2, rand3, rand1),
        )
        št += 1
      } else {
        št = 0
      }
    }
  }
})
