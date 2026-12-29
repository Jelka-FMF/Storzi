import { initializeJelka } from 'jelka'
import { basic, colors, lights, shapes } from 'jelka/interface'

initializeJelka()

basic.onFrame(function (frameNumber, timeSinceStart) {
  lights.resetLights(lights.getLights())
  lights.setLights(lights.getLights(), colors.cmykColor(70, 0, 0, 0))
  lights.setLights(shapes.sphere(0, 0, 50, frameNumber % 50, 5), colors.cmykColor(0, 0, 58, 0))
  lights.setLights(lights.randomLight(), colors.rgbColor(255, 0, 0))
})
