import { initializeJelka } from 'jelka'
import { basic, colors, lights, shapes } from 'jelka/interface'

initializeJelka()

basic.onFrame(function (frameNumber, timeSinceStart) {
  lights.setLights(shapes.plane(0, 0, frameNumber % 100, 0, 90, 10), colors.rgbColor(255, 0, 0))
  lights.setLights(
    shapes.plane(0, 0, (frameNumber + 33) % 100, 0, 90, 10),
    colors.rgbColor(255, 255, 255),
  )
  lights.setLights(
    shapes.plane(0, 0, (frameNumber + 67) % 100, 0, 90, 10),
    colors.rgbColor(0, 255, 0),
  )
  lights.setLights(shapes.plane(0, 0, 50, frameNumber % 360, 0, 5), colors.rgbColor(255, 255, 0))
  lights.setLights(
    shapes.plane(0, 0, 50, (frameNumber + 90) % 360, 0, 5),
    colors.rgbColor(255, 255, 0),
  )
})
