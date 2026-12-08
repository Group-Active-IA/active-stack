package drivers

import "bufio"

// MaxWireLine is the largest line of an agent's protocol a driver keeps.
const MaxWireLine = 1 << 20

// ReadLine returns the next line. A line longer than limit is consumed and
// reported as too long instead of ending the stream: one huge tool result must
// not close the chat.
func ReadLine(r *bufio.Reader, limit int) (line []byte, tooLong bool, err error) {
	for {
		chunk, isPrefix, readErr := r.ReadLine()
		if readErr != nil {
			return line, tooLong, readErr
		}
		if !tooLong {
			if len(line)+len(chunk) > limit {
				tooLong, line = true, nil
			} else {
				line = append(line, chunk...)
			}
		}
		if !isPrefix {
			return line, tooLong, nil
		}
	}
}
