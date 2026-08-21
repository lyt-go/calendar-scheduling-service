package availabilitymodel

type View struct {
	CalendarID string
	Labels     []string
	Revision   int
}

func Clone(view *View) *View {
	if view == nil {
		return nil
	}
	copy := *view
	copy.Labels = append([]string(nil), view.Labels...)
	return &copy
}
