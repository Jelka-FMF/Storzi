import { initializeJelka } from 'jelka'
import { basic, colors, lights, shapes } from 'jelka/interface'

initializeJelka()

basic.onFrame(function (frameNumber, timeSinceStart) {
  lights.resetLights(lights.getLights())
  lights.setLights(shapes.plane(0, 0, 50, frameNumber, 0, 15), colors.rgbColor(0, 255, 0))
  lights.setLights(shapes.plane(0, 0, 50, 90 + frameNumber, 0, 15), colors.rgbColor(250, 0, 0))
  lights.setLights(shapes.plane(0, 0, 50, 45 + frameNumber, 0, 15), colors.rgbColor(255, 255, 0))
  lights.setLights(shapes.plane(0, 0, 50, 135 + frameNumber, 0, 15), colors.rgbColor(64, 224, 208))
})
