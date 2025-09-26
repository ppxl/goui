package main

import (
	"fmt"
	"image"
	"image/color"
	"log"

	"golang.org/x/exp/shiny/driver"
	"golang.org/x/exp/shiny/screen"
	"golang.org/x/mobile/event/key"
	"golang.org/x/mobile/event/lifecycle"
	"golang.org/x/mobile/event/mouse"
	"golang.org/x/mobile/event/paint"
	"golang.org/x/mobile/event/size"
)

var (
	red   = color.RGBA{0xff, 0x00, 0x00, 0xff}
	green = color.RGBA{0x00, 0xff, 0x1f, 0xff}
	white = color.RGBA{0xff, 0xff, 0xff, 0xff}
)

func main() {
	driver.Main(func(s screen.Screen) {
		w, err := s.NewWindow(&screen.NewWindowOptions{
			Title: "Mega AI Example",
		})
		if err != nil {
			log.Fatal(err)
		}
		defer w.Release()

		size0 := image.Point{X: 256, Y: 256}
		buf, err := s.NewBuffer(size0)
		if err != nil {
			log.Fatal(err)
		}
		defer buf.Release()

		tex, err := s.NewTexture(size0)
		if err != nil {
			log.Fatal(err)
		}
		defer tex.Release()
		tex.Upload(image.Point{}, buf, buf.Bounds())

		var sz size.Event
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

			case key.Event:
				if e.Code == key.CodeEscape {
					return
				}

			case paint.Event:
				drawPixel(e, sz, w, buf, tex)

			case size.Event:
				sz = e
			case mouse.Event:
				if e.Button == mouse.ButtonLeft {
					fmt.Printf(format, e)
				}

			case error:
				log.Print(e)
			}
		}
	})
}

func drawPixel(paintE paint.Event, sizeE size.Event, w screen.Window, buf screen.Buffer, tex screen.Texture) {
	const inset = 0

	w.Fill(sizeE.Bounds(), white, screen.Src)
	//w.Upload(image.Point{20, 0}, buf, buf.Bounds())

	// By default, draw the entirety of the texture using the Over operator
	//op := screen.Over

	maxX := sizeE.Bounds().Max.X
	maxY := sizeE.Bounds().Max.Y
	log.Printf("=========== %d, %d", maxX, maxY)

	const xSteps = 64
	const ySteps = 64
	xStepSize := maxX / xSteps
	yStepSize := maxY / ySteps
	log.Printf("=========== %d pixel per step", xSteps)

	colCounter := 0
	for sy := 0; sy < maxY; sy += yStepSize {
		colCounter++
		for sx := 0; sx < maxX; sx += xStepSize {
			colCounter++
			dx := sx
			dy := sy
			dx2 := sx + xStepSize
			dy2 := sy + yStepSize
			col := green
			if colCounter%2 == 0 {
				col = red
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
