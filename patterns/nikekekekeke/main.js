import { initializeJelka } from 'jelka'
import { basic, colors, lights, shapes } from 'jelka/interface'

initializeJelka()

basic.onFrame(function (frameNumber, timeSinceStart) {
  lights.setLights(lights.randomLight(), colors.cmykColor(71, 17, 0, 0))
  lights.setLights(lights.randomLight(), colors.cmykColor(40, 0, 0, 0))
  lights.setLights(lights.randomLight(), colors.cmykColor(60, 0, 0, 0))
  lights.setLights(lights.randomLight(), colors.cmykColor(100, 20, 0, 30))
})
