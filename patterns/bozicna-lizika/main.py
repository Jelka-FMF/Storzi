import math

from jelka import Jelka
from jelka.types import Color


def diagonal(x, y, z, rotation_offset):
    # Create a diagonal pattern that rotates around the structure
    # Combine x and y to create a diagonal line, then rotate based on time
    diagonal_value = (x + y) * 10
    rotated_value = (diagonal_value + rotation_offset) % 2.0

    # Create alternating red and white strips
    if rotated_value < 1.0:
        return Color(255, 255, 255)  # White
    else:
        return Color(255, 0, 0)  # Red


def callback(jelka: Jelka):
    # Rotate based on elapsed time
    rotation_offset = jelka.elapsed_time * 2

    for light, position in jelka.positions_normalized.items():
        # Get x, y coordinates and center them on the tree center
        x, y, z = position[0], position[1], position[2]

        # Offset to center (0.5, 0.5) is the center of normalized coordinates
        x_centered = x - 0.25
        y_centered = y - 0.25

        # Calculate angle around the vertical axis (cone axis)
        # atan2 gives angle from -pi to pi
        angle = math.atan2(y_centered, x_centered)

        # Apply rotation and normalize to 0-2pi range
        rotated_angle = (angle + rotation_offset) % (2 * math.pi)

        # Create alternating red and white bands
        # Divide the circle into bands (8 bands = 4 red, 4 white)
        band = (rotated_angle / (2 * math.pi)) * 8

        # Alternate colors based on which band we're in
        if int(band) % 2 == 0:
            color = Color(255, 255, 255)  # White
        else:
            color = Color(255, 0, 0)  # Red

        jelka.set_light(light, color.vivid())


def main():
    jelka = Jelka(60)
    jelka.run(callback)


main()
