package core

// yankLines yanks count lines from the cursor line, fewer at the end of the
// buffer. The cursor stays where it is, and the lines stay highlighted.
func yankLines(editor Editor, buffer Buffer, count int) *EditorError {
	startLine := buffer.GetCursor().Position.Row
	endLine := min(startLine+count-1, buffer.LineCount()-1)
	start := Position{Row: startLine}
	end := Position{Row: endLine, Col: max(buffer.LineRuneCount(endLine)-1, 0)}

	setYankHighlight(editor, Range{Start: start, End: end, Type: SelectionLine})
	if err := yankText(editor, textIn(buffer, start, end, registerLinewise)); err != nil {
		setYankHighlight(editor, Range{})
		return &EditorError{
			id:  ErrFailedToYankId,
			err: err,
		}
	}
	return nil
}
