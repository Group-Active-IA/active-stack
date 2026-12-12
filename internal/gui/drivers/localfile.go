package drivers

import (
	"fmt"
	"strings"
)

// Limits of the files uploaded to a chat's folder.
const (
	// MaxLocalPDFBytes is the largest PDF Claude Code's Read tool opens by pages.
	MaxLocalPDFBytes = 100 << 20
	// MaxLocalFilesPerChat and MaxLocalBytesPerChat keep the folder of one chat
	// from filling the disk (text files count too).
	MaxLocalFilesPerChat = 50
	MaxLocalBytesPerChat = 500 << 20
	// MaxMessageLocalFiles bounds the uploads one message points to.
	MaxMessageLocalFiles = 10
)

// LocalFile is a PDF the person uploaded, stored by the server inside the
// chat's folder. Name is only a label for the conversation.
type LocalFile struct {
	Name string
	// Path is the PDF, TextPath the text extracted from it (empty: none).
	Path     string
	TextPath string
	// Pages is the page count the browser reported (0: unknown).
	Pages int
	Bytes int
	// PDFTools is the folder of the PDF tools when they are ready as the message
	// is sent ("" otherwise). The agent is told every time: an agent started
	// before the install may not find them by itself, so it gets the path.
	PDFTools string
}

// Label is how the file shows in the conversation, like Attachment.Label.
func (f LocalFile) Label() string {
	return fmt.Sprintf("📎 %s (%d KB)", f.Name, (f.Bytes+1023)/1024)
}

// Size spells the byte count the way the agent is told about it.
func (f LocalFile) Size() string {
	return fmt.Sprintf("%.1f MB", float64(f.Bytes)/(1<<20))
}

// Quote makes a name safe inside the instruction text sent to the agent.
func Quote(name string) string {
	return strings.NewReplacer(`"`, `'`, "\r", " ", "\n", " ").Replace(name)
}
