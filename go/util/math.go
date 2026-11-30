package util

type Coordinates struct {
	X, Y int
}

var (
	Up    = Coordinates{0, -1}
	Down  = Coordinates{0, 1}
	Left  = Coordinates{-1, 0}
	Right = Coordinates{1, 0}
)

func ManhattanDistance(p1, p2 Coordinates) int {
	return Abs(p2.Y-p1.Y) + Abs(p1.X-p2.X)
}

// solveLinearEquation accepts the coeffecients of two linear equations:
//
//	a1x + b1y = c1
//	a2x + b2y = c2
//
// the function retruns two values:
//
// boolen - to indicate if the value of X and Y are whole numbers or not.
// coordinates - actual values for X and Y
func SolveLinearEquation(a, b, c Coordinates) (bool, Coordinates) {
	x := ((b.X * (-c.Y)) - (b.Y * (-c.X))) / ((a.X * b.Y) - (a.Y * b.X))
	y := (((-c.X) * a.Y) - ((-c.Y) * a.X)) / ((a.X * b.Y) - (a.Y * b.X))
	if (((b.X*(-c.Y))-(b.Y*(-c.X)))%((a.X*b.Y)-(a.Y*b.X)) == 0) &&
		((((-c.X)*a.Y)-((-c.Y)*a.X))%((a.X*b.Y)-(a.Y*b.X)) == 0) {
		return true, Coordinates{x, y}
	}
	return false, Coordinates{x, y}
}

func Abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func Gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return Abs(a)
}

func Gcd64(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return Abs64(a)
}

func Abs64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func Mod(a, b int) int {
	return ((a % b) + b) % b
}
