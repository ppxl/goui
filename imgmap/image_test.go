package imgmap

import (
	"image"
	"image/color"
	"reflect"
	"testing"
)

func Test_smoothFunc(t *testing.T) {
	type args struct {
		currPixel image.Point
		pixels    matrix
	}
	tests := []struct {
		name      string
		args      args
		wantPoint image.Point
		wantColor color.RGBA
	}{
		{
			name: "turn all black",
			args: args{
				currPixel: image.Point{X: 1, Y: 1},
				pixels: []color.RGBA{
					{R: 255, G: 255, B: 255, A: 255}, {R: 255, G: 255, B: 255, A: 255}, {R: 255, G: 255, B: 255, A: 255},
					{R: 255, G: 255, B: 255, A: 255}, {R: 255, G: 255, B: 255, A: 255}, {R: 255, G: 255, B: 255, A: 255},
					{R: 255, G: 255, B: 255, A: 255}, {R: 255, G: 255, B: 255, A: 255}, {R: 255, G: 255, B: 255, A: 255}},
			},
			wantPoint: image.Point{X: 1, Y: 1},
			wantColor: color.RGBA{R: 255, G: 255, B: 255, A: 255}},
		{
			name: "turn all white",
			args: args{
				currPixel: image.Point{X: 1, Y: 1},
				pixels: []color.RGBA{
					{R: 0, G: 0, B: 0, A: 255}, {R: 0, G: 0, B: 0, A: 255}, {R: 0, G: 0, B: 0, A: 255},
					{R: 0, G: 0, B: 0, A: 255}, {R: 0, G: 0, B: 0, A: 255}, {R: 0, G: 0, B: 0, A: 255},
					{R: 0, G: 0, B: 0, A: 255}, {R: 0, G: 0, B: 0, A: 255}, {R: 0, G: 0, B: 0, A: 255}},
			},
			wantPoint: image.Point{X: 1, Y: 1},
			wantColor: color.RGBA{R: 0, G: 0, B: 0, A: 255}},
		{
			name: "turn singular color 50-50 mix to grey",
			args: args{
				currPixel: image.Point{X: 1, Y: 1},
				pixels: []color.RGBA{
					{R: 128, G: 128, B: 128, A: 255}, {R: 0, G: 0, B: 0, A: 255}, {R: 255, G: 255, B: 255, A: 255},
					{R: 128, G: 128, B: 128, A: 255}, {R: 0, G: 0, B: 0, A: 255}, {R: 255, G: 255, B: 255, A: 255},
					{R: 128, G: 128, B: 128, A: 255}, {R: 0, G: 0, B: 0, A: 255}, {R: 255, G: 255, B: 255, A: 255}},
			},
			wantPoint: image.Point{X: 1, Y: 1},
			wantColor: color.RGBA{R: 127, G: 127, B: 127, A: 255}},
		{
			name: "turn red/green/black mix to ugly olive-green",
			args: args{
				currPixel: image.Point{X: 1, Y: 1},
				pixels: []color.RGBA{
					{R: 128, G: 0, B: 0, A: 255}, {R: 0, G: 128, B: 0, A: 255}, {R: 255, G: 255, B: 255, A: 255},
					{R: 128, G: 0, B: 0, A: 255}, {R: 0, G: 128, B: 0, A: 255}, {R: 255, G: 255, B: 255, A: 255},
					{R: 128, G: 0, B: 0, A: 255}, {R: 0, G: 128, B: 0, A: 255}, {R: 255, G: 255, B: 255, A: 255}},
			},
			wantPoint: image.Point{X: 1, Y: 1},
			wantColor: color.RGBA{R: 127, G: 127, B: 85, A: 255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotPoint, gotPointColor := smoothFunc(tt.args.currPixel, tt.args.pixels)
			if !reflect.DeepEqual(gotPoint, tt.wantPoint) {
				t.Errorf("smoothFunc() gotPoint = %v, want %v", gotPoint, tt.wantPoint)
			}
			if !reflect.DeepEqual(gotPointColor, tt.wantColor) {
				t.Errorf("smoothFunc() gotPointColor = %v, want %v", gotPointColor, tt.wantColor)
			}
		})
	}
}
