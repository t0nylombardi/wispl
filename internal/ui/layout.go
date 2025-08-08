package ui

type Layout struct {
	HeaderHeight int
	SepHeight    int
	StatusHeight int
	MinOutput    int
	MinEditor    int
}

func DefaultLayout() Layout {
	return Layout{
		HeaderHeight: 1,
		SepHeight:    1,
		StatusHeight: 1,
		MinOutput:    4,
		MinEditor:    5,
	}
}

func (l Layout) Compute(totalW, totalH int) (editorW, editorH, outputW, outputH int) {
	outH := l.MinOutput
	editorH = totalH - (l.HeaderHeight + l.SepHeight + l.StatusHeight + outH)
	if editorH < l.MinEditor {
		editorH = l.MinEditor
		outH = totalH - (l.HeaderHeight + l.SepHeight + l.StatusHeight + editorH)
		if outH < 1 {
			outH = 1
		}
	}
	// named return vars, so we just assign directly
	editorW = totalW
	outputW = totalW
	outputH = outH
	return
}
