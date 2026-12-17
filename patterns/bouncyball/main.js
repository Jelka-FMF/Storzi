import { initializeJelka } from 'jelka'
import { basic, colors, lights, shapes } from 'jelka/interface'

initializeJelka()

let y_vel = 10
let y = 100
let col = colors.randomColor()

basic.setFrameRate(20)

basic.onFrame(function (frameNumber, timeSinceStart) {
  y += y_vel
  if (y < 15) {
    y = 15
    y_vel = (0 - y_vel) * 0.9
  }
  y_vel += -5
  lights.resetLights(lights.getLights())
  lights.setLights(shapes.ball(0, 0, y, 15), col)
})
