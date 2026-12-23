import { initializeJelka } from 'jelka'
import { basic, colors, lights, shapes } from 'jelka/interface'

initializeJelka()

basic.onFrame(function (frameNumber, timeSinceStart) {
  lights.resetLights(lights.getLights())
  lights.setLights(lights.getLights(), colors.rgbColor(0, 25, 150))
  lights.setLights(shapes.cylinder(0, 0, 50, 90, 0, 10, 100), colors.rgbColor(255, 255, 0))
  lights.setLights(shapes.plane(0, 0, 50, 0, frameNumber, 5), colors.rgbColor(255, 255, 0))
  lights.setLights(shapes.plane(0, 0, 50, 0, frameNumber + 60, 5), colors.rgbColor(255, 255, 0))
  lights.setLights(shapes.plane(0, 0, 50, 0, frameNumber + 120, 5), colors.rgbColor(255, 255, 0))
})
