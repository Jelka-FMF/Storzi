import { initializeJelka } from 'jelka'
import { basic, colors, lights, shapes } from 'jelka/interface'

initializeJelka()

basic.setFrameRate(4)

basic.onFrame(function (frameNumber, timeSinceStart) {
  lights.resetLights(lights.getLights())
  lights.setLights(shapes.plane(0, 100, 50, 0, frameNumber ** 40, 30), colors.randomColor())
  lights.setLights(shapes.plane(0, 50, 50, 0, frameNumber * 40, 30), colors.randomColor())
  lights.setLights(shapes.plane(20, 0, 50, 0, frameNumber * 40, 30), colors.randomColor())
  lights.setLights(shapes.plane(-20, 0, 50, 0, frameNumber * 20, 30), colors.randomColor())
  lights.setLights(shapes.plane(0, 0, 50, 0, frameNumber ** 10, 30), colors.randomColor())
})
