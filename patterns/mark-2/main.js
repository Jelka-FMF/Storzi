import { initializeJelka } from 'jelka'
import { basic, colors, lights, shapes } from 'jelka/interface'

initializeJelka()

basic.onFrame(function (frameNumber, timeSinceStart) {
  lights.resetLights(lights.getLights())
  lights.setLights(shapes.plane(0, 0, 50, frameNumber + 45, 0, 10), colors.rgbColor(0, 255, 0))
  lights.setLights(shapes.plane(0, 0, 70, frameNumber + 135, 0, 10), colors.rgbColor(255, 0, 0))
  lights.setLights(shapes.plane(0, 0, 30, frameNumber + 270, 0, 10), colors.rgbColor(0, 0, 255))
  lights.setLights(shapes.plane(0, 0, 10, frameNumber, 0, 10), colors.rgbColor(0, 115, 255))
})
