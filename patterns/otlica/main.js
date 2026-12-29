import { initializeJelka } from 'jelka'
import { basic, colors, lights, shapes } from 'jelka/interface'

initializeJelka()

basic.setFrameRate(1)

let xos = 17

basic.onFrame(function (frameNumber, timeSinceStart) {
  lights.setLights(shapes.plane(xos, 0, 50, 0, 17, 10), colors.randomColor())
  if (xos > -40) {
    xos += -10
  } else {
    xos = 17
  }
})
