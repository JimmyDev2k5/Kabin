package minibar

// Sequence identifies a single submission, including while its run ID is pending.
type Command struct {
	Sequence uint64
	Revision int
	Action   string
	Prompt   string
}

var Commands = make(chan Command, 16)
