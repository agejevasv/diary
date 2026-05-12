package ui

type notice struct {
	text  string
	isErr bool
}

func info(s string) notice   { return notice{text: s} }
func errs(s string) notice   { return notice{text: s, isErr: true} }
func (n notice) empty() bool { return n.text == "" }

func (n notice) render() string {
	if n.empty() {
		return ""
	}
	if n.isErr {
		return errorStyle.Render(n.text)
	}
	return dimStyle.Render(n.text)
}
