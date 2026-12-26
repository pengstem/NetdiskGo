// Package document renders PDF and Office pages in memory with Ivy.
package document

import "image"

// Page is the size of a page in points.
type Page struct{ Width, Height float64 }

// Part is a part of a page, in fractions of its width and height from
// its top left.
type Part struct{ X, Y, W, H float64 }

// Whole is the whole page.
var Whole = Part{W: 1, H: 1}

// Render draws page i (from 0) width pixels wide.
func (d *Doc) Render(i, width int) (*image.RGBA, error) {
	return d.RenderPart(i, Whole, width)
}
