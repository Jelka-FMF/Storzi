import { initializeJelka } from 'jelka'
import { basic, colors, lights, shapes } from 'jelka/interface'

initializeJelka()

basic.setFrameRate(20)

basic.onFrame(function (frameNumber, timeSinceStart) {
  lights.setLights(
    shapes.plane(0, 0, 100, frameNumber * 9 - 60, 0, 10),
    colors.rgbColor(255, 255, 0),
  )
  lights.setLights(shapes.plane(0, 0, 100, frameNumber * 9, 0, 10), colors.rgbColor(0, 255, 0))
  for (let indeks = 0; indeks <= 15; indeks++) {
    lights.setLights(
      shapes.plane(0, 0, 10 + 15 * indeks - ((frameNumber * 0.75) % 120), frameNumber * 9, 90, 10),
      colors.rgbColor(0, 0, 0),
    )
  }
  lights.setLights(shapes.plane(0, 0, 95, 0, 90, 10), colors.rgbColor(255, 255, 0))
})
