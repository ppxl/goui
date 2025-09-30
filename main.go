package main

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"math/rand"

	"golang.org/x/exp/shiny/driver"
	"golang.org/x/exp/shiny/screen"
	"golang.org/x/mobile/event/key"
	"golang.org/x/mobile/event/lifecycle"
	"golang.org/x/mobile/event/mouse"
	"golang.org/x/mobile/event/paint"
	"golang.org/x/mobile/event/size"

	"github.com/ppxl/megaaiui/imgmap"
)

var (
	light = color.RGBA{R: 0x7f, G: 0x7f, B: 0x7f, A: 0xff}
	dark  = color.RGBA{R: 0x3e, G: 0x3e, B: 0x3e, A: 0xff}
)
var drawInColors = false

func main() {
	driver.Main(func(s screen.Screen) {
		w, err := s.NewWindow(&screen.NewWindowOptions{
			Title: "Mega AI Example",
		})
		if err != nil {
			log.Fatal(err)
		}
		defer w.Release()

		var sz size.Event

		isInDrawingMode := false
		currentDrawnPixels := make(map[image.Point]struct{})
		currentImage := imgmap.NewImg(1024, 768)

		for {
			e := w.NextEvent()

			// This print message is to help programmers learn what events this
			// example program generates. A real program shouldn't print such
			// messages; they're not important to end users.
			format := "got %#v\n"
			if _, ok := e.(fmt.Stringer); ok {
				format = "got %v\n"
			}

			switch e := e.(type) {
			case lifecycle.Event:
				if e.To == lifecycle.StageDead {
					return
				}
				log.Printf(format, e)
			case key.Event:
				if e.Code == key.CodeEscape {
					return
				}
				log.Printf(format, e)
			case paint.Event:
				drawCheckersOnUI(sz, w)
				log.Printf(format, e)
			case size.Event:
				sz = e
				log.Printf(format, e)
			case mouse.Event:
				if e.Button == mouse.ButtonRight {
					cleanUpImage(sz, w, currentImage)
					continue
				}
				if e.Button == mouse.ButtonMiddle {
					checkImageIntoMegaAiMachinery(currentDrawnPixels)
					continue
				}

				if e.Button == mouse.ButtonLeft {
					switch {
					case e.Direction == mouse.DirPress:
						isInDrawingMode = true
						fmt.Printf("Drawing mode at %0.f/%0.f: on\n", e.X, e.Y)
					case e.Direction == mouse.DirRelease:
						isInDrawingMode = false
						fmt.Printf("Drawing mode at %0.f/%0.f: off\n", e.X, e.Y)
					default:
					}
				}
				if isInDrawingMode {
					fmt.Printf("Drawing mode at %0.f/%0.f\n", e.X, e.Y)
					drawSingleRect(e, sz, w, currentImage)
				}
			case error:
				log.Printf(format, e)
			}
		}
	})
}

func cleanUpImage(sz size.Event, w screen.Window, currImage *imgmap.Image) {
	currImage = imgmap.NewImg(1024, 768)
	drawCheckersOnUI(sz, w)
}

func checkImageIntoMegaAiMachinery(pixels map[image.Point]struct{}) {

}

func drawSingleRect(e mouse.Event, sizeE size.Event, w screen.Window, currentImage *imgmap.Image) {
	maxX := sizeE.Bounds().Max.X
	maxY := sizeE.Bounds().Max.Y

	const xSteps = 64
	const ySteps = 64
	xStepSize := maxX / xSteps
	yStepSize := maxY / ySteps

	colCounter := 0
	imgXCounter := 0
	imgYCounter := 0

	for sy := 0; sy < maxY; sy += yStepSize {
		colCounter++
		imgYCounter = sy / yStepSize
		for sx := 0; sx < maxX; sx += xStepSize {
			imgXCounter = sx / xStepSize
			dx := sx
			dy := sy
			dx2 := sx + xStepSize
			dy2 := sy + yStepSize

			isInTargetRect := int(e.X) >= dx && int(e.X) <= dx2 && int(e.Y) >= dy && int(e.Y) <= dy2
			if !isInTargetRect {
				continue
			}

			rgb := []uint8{255, 255, 255}
			if drawInColors {
				for i := 0; i < 3; i++ {
					val := rand.Intn(254)
					rgb[i] = uint8(val)
				}
			}
			col := color.RGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 0xff}
			err := currentImage.Draw(image.Point{X: imgXCounter, Y: imgYCounter}, col)
			if err != nil {
				panic(err.Error())
			}
			w.Fill(image.Rect(dx, dy, dx2, dy2), col, screen.Over)

			log.Printf("====== %v ===== %d, %d ; %d, %d", col, dx, dy, dx2, dy2)
		}
	}

	w.Publish()
}

func drawCheckersOnUI(sizeE size.Event, w screen.Window) {
	maxX := sizeE.Bounds().Max.X
	maxY := sizeE.Bounds().Max.Y
	//log.Printf("=========== %d, %d", maxX, maxY)

	const xSteps = 64
	const ySteps = 64
	xStepSize := maxX / xSteps
	yStepSize := maxY / ySteps
	//log.Printf("=========== %d pixel per step", xSteps)

	colCounter := 0
	for sy := 0; sy < maxY; sy += yStepSize {
		colCounter++
		for sx := 0; sx < maxX; sx += xStepSize {
			colCounter++
			dx := sx
			dy := sy
			dx2 := sx + xStepSize
			dy2 := sy + yStepSize
			col := dark
			if colCounter%2 == 0 {
				col = light
			}
			if sy == 0 {
				//log.Printf("====== rect size ===== %d, %d ", dx2-dx, dy2-dy)
			}

			w.Fill(image.Rect(dx, dy, dx2, dy2), col, screen.Src)

			//log.Printf("====== %v ===== %d, %d ; %d, %d", col, dx, dy, dx2, dy2)
		}
	}

	w.Publish()
}
