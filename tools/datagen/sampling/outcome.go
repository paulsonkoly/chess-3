package sampling

type Outcome struct{}

func (o Outcome) Dim() int { return 3 }

func (o Outcome) Value(bwdl BWDL) int {
	return int(bwdl.WDL)
}
