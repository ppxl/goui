// Package image contains functionalities to project the visual drawing screen onto a memory image. This image can be
// used to inspect or transform.
package imgmap

import (
	"fmt"
	img "image"
	"image/color"
	"log"
)

type Image struct {
	coords map[img.Point]color.RGBA
	dimX   int
	dimY   int
}

// New creates a new logic image with the given dimensions.
func NewImg(stepsX, stepsY int) *Image {
	blackCoords := make(map[img.Point]color.RGBA)

	for stepY := 0; stepY < stepsY; stepY++ {
		for stepX := 0; stepX < stepsX; stepX++ {
			blackCoords[img.Point{X: stepX, Y: stepY}] = color.RGBA{A: 0xFF}
		}
	}

	currentImage := &Image{
		coords: blackCoords,
		dimX:   stepsX,
		dimY:   stepsY,
	}

	return currentImage
}

func (i *Image) IterateWithMatrix(modifier func(currPoint img.Point, surroundingPixels matrix) (point img.Point, pointColor color.RGBA)) error {
	for stepY := 0; stepY < i.dimY; stepY++ {
		for stepX := 0; stepX < i.dimX; stepX++ {
			theMatrix, err := i.getMatrixFor(stepX, stepY)
			if err != nil {
				return fmt.Errorf("failed to getMatrixFor(%d, %d): %w", stepX, stepY, err)
			}

			currPoint := img.Point{X: stepX, Y: stepY}
			point, pointColor := modifier(currPoint, theMatrix)
			i.coords[point] = pointColor
		}
	}

	return nil
}

// matrix is a 3x3 pixel container realized as mono-dimensional slice for simplicity reasons.
// pixel (0,0) would be element 0, while pixel (3,3) would be element 8
type matrix []color.RGBA

// getMatrixFor returns a surrounding 3x3 pixel matrix of the give
func (i *Image) getMatrixFor(x int, y int) (matrix, error) {
	if x < 0 || x >= i.dimX || y < 0 || y >= i.dimY {
		return nil, fmt.Errorf("cannot address pixel %d,%d outside the image's dimension: %d, y: %d", x, y, i.dimX, i.dimY)
	}

	theMatrix := matrix{}
	for yDelta := -1; y < 1; y++ {
		for xDelta := -1; x < 1; x++ {
			isPixelOnBorderRowOrColumn := x+xDelta < -1 || y+yDelta == -1 || x+xDelta == i.dimX || y+yDelta == i.dimY
			if isPixelOnBorderRowOrColumn {
				theMatrix = append(theMatrix, color.RGBA{A: 0xFF})
				continue
			}
			// with the first pixel check and the border check it should be safe to access a pixel directly
			theMatrix = append(theMatrix, i.coords[img.Point{X: x + xDelta, Y: y + yDelta}])
		}
	}

	return theMatrix, nil
}

// Draw changes the color of a single pixel in this image.
func (i *Image) Draw(point img.Point, pointColor color.RGBA) error {
	if point.X >= i.dimX {
		return fmt.Errorf("cannot draw on pixel %s outside image dimension %d;%d", point.String(), i.dimX, i.dimY)
	}
	if point.Y >= i.dimY {
		return fmt.Errorf("cannot draw on pixel %s outside image dimension %d;%d", point.String(), i.dimX, i.dimY)
	}

	log.Printf("drawing %s\n", point.String())

	i.coords[point] = pointColor
	return nil
}

// SmoothAll changes the color of all pixel in this image to the average of its surrounding pixels.
func (i *Image) SmoothAll() error {
	return i.IterateWithMatrix(smoothFunc)
}

func smoothFunc(currPixel img.Point, pixels matrix) (point img.Point, pointColor color.RGBA) {
	// a better solution to avoid a black bias average on extreme pixels like 0,0 or dimx,dimy would be to exclude the
	// pixels from averaging. This could be done with the pixel's alpha channel (set to zero f.i.)
	r, g, b := 0, 0, 0

	for _, matrixPixel := range pixels {
		r += int(matrixPixel.R)
		g += int(matrixPixel.G)
		b += int(matrixPixel.B)
	}
	pointColor.R = uint8(r / len(pixels))
	pointColor.G = uint8(g / len(pixels))
	pointColor.B = uint8(b / len(pixels))
	pointColor.A = 255
	return currPixel, pointColor
}
