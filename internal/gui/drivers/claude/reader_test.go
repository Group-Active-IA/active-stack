package claude

import (
	"bufio"
	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"strings"
	"testing"
)

func TestReadLineSkipsOversizeAndKeepsGoing(t *testing.T) {
	input := strings.Repeat("x", 100) + "\n" + `{"type":"result"}` + "\n"
	r := bufio.NewReaderSize(strings.NewReader(input), 16)

	line, tooLong, err := drivers.ReadLine(r, 50)
	if err != nil || !tooLong || line != nil {
		t.Fatalf("oversize: line=%q tooLong=%v err=%v", line, tooLong, err)
	}
	line, tooLong, err = drivers.ReadLine(r, 50)
	if err != nil || tooLong || string(line) != `{"type":"result"}` {
		t.Fatalf("next line: line=%q tooLong=%v err=%v", line, tooLong, err)
	}
}
