import math
import time
import random

from jelka import Jelka
from jelka.types import Color


def ravnina(x, y, d, frame):
    return y < frame % 100 / 100 + d and y > frame % 100 / 100


def callback(jelka: Jelka):
    for i, (x, y, z) in jelka.positions_normalized.items():
        if ravnina(x, z, 0.1, jelka.frame - 10):
            jelka.set_light(i, Color(255, 0, 0))
        elif ravnina(x, z, 0.1, jelka.frame):
            jelka.set_light(i, Color(0, 255, 0))
        elif ravnina(x, z, 0.1, jelka.frame + 10):
            jelka.set_light(i, Color(90, 200, 200))
        elif ravnina(x, z, 0.1, jelka.frame - 20):
            jelka.set_light(i, Color(200, 0, 100))
        elif ravnina(x, z, 0.1, jelka.frame + 20):
            jelka.set_light(i, Color(200, 50, 200))
        elif ravnina(x, z, 0.1, jelka.frame - 30):
            jelka.set_light(i, Color(0, 0, 255))
        elif ravnina(x, z, 0.1, jelka.frame - 40):
            jelka.set_light(i, Color(205, 100, 50))
        elif ravnina(x, z, 0.1, jelka.frame - 50):
            jelka.set_light(i, Color(0, 100, 150))
        elif ravnina(x, z, 0.1, jelka.frame - 60):
            jelka.set_light(i, Color(255, 0, 255))

        else:
            jelka.set_light(i, Color(255, 255, 0))


def main():
    jelka = Jelka(60)
    jelka.run(zelena)


def zelena(jelka: Jelka):
    x = 10 * jelka.frame % 900
    for i in range(1000):
        if i > 0 and i < 100 and x > 0 and x < 100:
            jelka.set_light(i, Color(255, 0, 0))
        elif i > 100 and i < 200 and x > 100 and x < 200:
            jelka.set_light(i, Color(0, 255, 0))
        elif i > 200 and i < 300 and x > 200 and x < 300:
            jelka.set_light(i, Color(0, 0, x / 2))
        elif i > 300 and i < 400 and x > 300 and x < 400:
            jelka.set_light(i, Color(255, 255, 0))
        elif i > 400 and i < 500 and x > 400 and x < 500:
            jelka.set_light(i, Color(0, 255, 255))
        elif i > 500 and i < 600 and x > 500 and x < 600:
            jelka.set_light(i, Color(255, 0, 255))
        elif i > 600 and i < 700 and x > 600 and x < 700:
            jelka.set_light(i, Color(100, 255, 0))
        elif i > 700 and i < 800 and x > 700 and x < 800:
            jelka.set_light(i, Color(200, 100, 100))
        elif i > 800 and i < 900 and x > 800 and x < 900:
            jelka.set_light(i, Color(100, 255, 60))
        else:
            jelka.set_light(i, Color(random.randint(0, 255), random.randint(0, 255), x))
    time.sleep(0.5)


def call(jelka: Jelka):
    n = 0.1
    for i, (x, y, z) in jelka.positions_normalized.items():
        if ravnina(x, y, n, jelka.frame):
            n += 0.1
            jelka.set_light(i, Color(255, 255, 255))
        else:
            jelka.set_light(i, Color(0, 0, 0))


def back(jelka: Jelka):
    for i, (x, y, z) in jelka.positions_normalized.items():
        if ravnina(0.1, x, z, jelka.frame - 10):
            jelka.set_light(i, Color(255, 0, 0))
        elif ravnina(0.1, x, z, jelka.frame):
            jelka.set_light(i, Color(0, 255, 0))
        elif ravnina(0.1, x, z, jelka.frame + 10):
            jelka.set_light(i, Color(90, 200, 200))
        elif ravnina(0.1, x, z, jelka.frame - 20):
            jelka.set_light(i, Color(200, 0, 100))
        elif ravnina(0.1, x, z, jelka.frame + 20):
            jelka.set_light(i, Color(200, 50, 200))
        elif ravnina(0.1, x, z, jelka.frame - 30):
            jelka.set_light(i, Color(0, 0, 255))
        elif ravnina(0.1, x, z, jelka.frame - 40):
            jelka.set_light(i, Color(205, 100, 50))
        elif ravnina(0.1, x, z, jelka.frame - 50):
            jelka.set_light(i, Color(0, 100, 150))
        elif ravnina(0.1, x, z, jelka.frame - 60):
            jelka.set_light(i, Color(255, 0, 255))

        else:
            jelka.set_light(i, Color(255, 255, 0))


main()
