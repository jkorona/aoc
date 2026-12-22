package aoc2026_day7

import (
	"math"
	"strconv"
)

type Equation struct {
	coefficients map[string]float64
	rhsX, rhsY   float64
	used         bool
}

const epsilon = 1e-10

func eliminate(a, b *Equation, v string) {
	factor := a.coefficients[v] / b.coefficients[v]

	for name, coeff := range b.coefficients {
		a.coefficients[name] -= factor * coeff

		if math.Abs(a.coefficients[name]) < epsilon {
			delete(a.coefficients, name)
		}
	}

	a.rhsX -= factor * b.rhsX
	a.rhsY -= factor * b.rhsY
}

func descToEquation(v string, desc *Descriptor) *Equation {
	switch desc.kind {
	case Between:
		return &Equation{
			coefficients: map[string]float64{
				v:                 2,
				desc.opts["from"]: -1,
				desc.opts["to"]:   -1,
			},
		}
	case IsAt:
		return &Equation{
			coefficients: map[string]float64{
				v: 1,
			},
			rhsX: float64(desc.x),
			rhsY: float64(desc.y),
		}
	case IsFrom:
		dx, _ := strconv.Atoi(desc.opts["dx"])
		dy, _ := strconv.Atoi(desc.opts["dy"])
		return &Equation{
			coefficients: map[string]float64{
				v:                 1,
				desc.opts["from"]: -1,
			},
			rhsX: float64(dx),
			rhsY: float64(dy),
		}
	}
	return nil
}
