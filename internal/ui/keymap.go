package ui

const keyHints = "1-4 tabs  j/k move  enter inspect  r refresh  o open  a resume  ? help  q quit"

func nextView(v viewID) viewID {
	if v == viewSessions {
		return viewHome
	}
	return v + 1
}

func prevView(v viewID) viewID {
	if v == viewHome {
		return viewSessions
	}
	return v - 1
}
