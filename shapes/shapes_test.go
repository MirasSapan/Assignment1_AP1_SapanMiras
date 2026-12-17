package shapes

import (
	"math"
	"testing"
)

func TestFigures(t *testing.T) {
	cases := []struct {
		shape           Shape
		area, perimeter float64
	}{
		{Rectangle{3, 4}, 12, 14},
		{Circle{1}, math.Pi, 2 * math.Pi},
		{Square{2}, 4, 8},
		{Triangle{3, 4, 5}, 6, 12},
	}
	for _, tc := range cases {
		if tc.shape.Area() != tc.area || tc.shape.Perimeter() != tc.perimeter {
			t.Errorf("wrong measurements for %T", tc.shape)
		}
	}
}
