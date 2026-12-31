package yolo

import "math"

type vec struct{ x, y float64 }

func mixVec(a, b vec, t float64) vec {
	return vec{a.x + (b.x-a.x)*t, a.y + (b.y-a.y)*t}
}

func frac(x float64) float64 { return x - math.Floor(x) }

const (
	centerX     = (stageW - 1) / 2.0
	armsPerSide = 4
)

// agents are the colors of the agents that Yolo holds, by arm. The arms left
// out are empty.
var agents = map[int]ink{1: pink, 3: blue, 5: yellow, 7: pink}

// draw paints Yolo at t seconds.
func draw(c *canvas, t float64) {
	// Alternate arms are shaded and sit behind the others.
	for i := 0; i < armsPerSide; i += 2 {
		drawArm(c, t, i, -1, shade)
		drawArm(c, t, i, 1, shade)
	}
	for i := 1; i < armsPerSide; i += 2 {
		drawArm(c, t, i, -1, body)
		drawArm(c, t, i, 1, body)
	}
	x, y := c.project(vec{centerX, 6 + 0.6*math.Sin(t*4)})
	drawHead(c, x, y)
	drawFace(c, x, y, t)
}

// drawArm draws an arm and the agent it holds, if any. Arms are numbered outward
// from the head, and side is -1 for the left or 1 for the right.
func drawArm(c *canvas, t float64, index int, side float64, color ink) {
	i, id := float64(index), index
	if side > 0 {
		id += armsPerSide
	}
	phase := float64(id)
	wave := math.Sin(t*5 + phase*1.9)
	sway := math.Cos(t*3.7 + phase*2.3)

	// Arms fan out along the floor and curl up at the tip.
	reach := 10 + 3.6*i
	root := vec{centerX + side*2, 11}
	c1 := vec{centerX + side*reach*0.5, 15 - 0.3*i}
	c2 := vec{centerX + side*reach, 15.5}
	tip := vec{centerX + side*(reach+0.5*sway), 8.5 + 1.5*wave}

	agent, holding := agents[id]
	const steps = 60
	for s := range steps + 1 {
		u := float64(s) / steps
		x, y := c.project(mixVec(
			mixVec(mixVec(root, c1, u), mixVec(c1, c2, u), u),
			mixVec(mixVec(c1, c2, u), mixVec(c2, tip, u), u), u))
		c.set(x, y, color)
		if u < 0.6 { // thicker near the body
			c.set(x, y-1, color)
		}
	}

	if !holding {
		x, y := c.project(tip)
		c.set(x+int(side), y-1, color) // curl the tip outward
		return
	}
	// Now and then an arm tosses its agent up and catches it.
	if p := frac(t/1.7+phase*0.375) / 0.3; p < 1 {
		tip.y -= 3 * 4 * p * (1 - p)
	}
	drawAgent(c, tip, agent)
}

// drawAgent draws one of the little robots from the logo, standing on p.
func drawAgent(c *canvas, p vec, color ink) {
	x, y := c.project(p)
	for dy := range 3 {
		for dx := -1; dx <= 1; dx++ {
			c.set(x+dx, y-dy, color)
		}
	}
	c.set(x, y-3, color) // antenna
	c.set(x, y-1, eye)
}

// drawHead draws the head centered on a dot, so that it keeps its shape as it
// bobs.
func drawHead(c *canvas, x, y int) {
	rx, ry := 6.9*c.scale, 5.9*c.scale
	for dy := -int(ry); dy <= int(ry); dy++ {
		for dx := -int(rx); dx <= int(rx); dx++ {
			if math.Hypot(float64(dx)/rx, float64(dy)/ry) <= 1 {
				c.set(x+dx, y+dy, body)
			}
		}
	}

	// The dark spot from the logo, on the crown to Yolo's upper right.
	for dy := range 2 {
		for dx := range 2 {
			c.set(x+2+dx, y+dy-int(4*c.scale), shade)
		}
	}
}

// drawFace draws the face on a head centered at x, y. Yolo blinks, and glances
// to either side.
func drawFace(c *canvas, x, y int, t float64) {
	switch p := frac(t / 6); {
	case p > 0.3 && p < 0.45:
		x--
	case p > 0.75 && p < 0.9:
		x++
	}
	spread := 3
	if c.scale < 1 {
		spread = 2
	}
	blink := frac(t/2.9) > 0.95
	for _, side := range [...]int{-1, 1} {
		ex := x + side*spread
		if blink {
			c.set(ex, y, eye)
			c.set(ex+side, y, eye)
			continue
		}
		for dy := -1; dy <= 1; dy++ {
			c.set(ex, y+dy, eye)
			c.set(ex+side, y+dy, eye)
		}
		c.set(max(ex, ex+side), y-1, glint)
	}
	c.set(x, y+2, mouth)
}
