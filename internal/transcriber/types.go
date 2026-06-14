package transcriber

// Segment is a timed unit of transcribed text.
type Segment struct {
	StartMs int64
	EndMs   int64
	Text    string
}
