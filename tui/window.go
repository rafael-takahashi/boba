package tui

func windowStart(cursor, prevStart, size int) int {
	if size <= 0 {
		return 0
	}
	if cursor < prevStart {
		return cursor
	}
	if cursor >= prevStart+size {
		return cursor - size + 1
	}
	return prevStart
}
