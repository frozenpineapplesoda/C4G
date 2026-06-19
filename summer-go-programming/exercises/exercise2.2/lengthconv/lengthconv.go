package lengthconv

import "fmt"

type Yards float64
type Meters float64

func (y Yards) String() string  { return fmt.Sprintf("%g yds", y) }
func (m Meters) String() string { return fmt.Sprintf("%g m", m) }

func YToM(y Yards) Yards   { return Yards(y / 1.094) }
func MToY(m Meters) Meters { return Meters(m * 1.094) }
