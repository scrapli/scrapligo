package netconf

import (
	"bytes"
	"strconv"
	"time"
)

const (
	idOrSubMatchLen = 2
	endRPCSplitLen  = 2
)

func getID(match [][]byte) int {
	if len(match) != idOrSubMatchLen {
		return 0
	}

	id, _ := strconv.Atoi(string(match[1]))

	return id
}

// v1Dot1MessageComplete reports whether b holds all of the netconf 1.1 message it starts with.
//
// Matching the delimiter pattern alone can not tell: chunk data may contain a line that is just
// "##", and only a "##" *between* chunks ends the message, so follow the chunk sizes to find it.
//
// The channel drops "\r" and ansi escapes, which leaves a chunk that had any shorter than its
// announced size. Such a message never adds up, so also accept one that visibly ends.
func v1Dot1MessageComplete(b []byte) bool {
	return v1Dot1ChunksComplete(b) || getNetconfPatterns().v1Dot1EndOfReply.Match(b)
}

// v1Dot1ChunksComplete follows the chunk sizes in b and returns false if b ends before the
// end-of-chunks marker. Data that is not valid chunked framing is reported as complete: reading
// more would not help, and recording the response reports the parsing error.
func v1Dot1ChunksComplete(b []byte) bool {
	for {
		b = bytes.TrimLeft(b, "\n")

		if len(b) == 0 {
			return false
		}

		if b[0] != '#' {
			return true
		}

		size, rest, found := bytes.Cut(b[1:], []byte("\n"))

		if bytes.HasPrefix(size, []byte("#")) {
			return true
		}

		if !found {
			// the chunk header itself has not been fully read yet
			return false
		}

		chunkSize, err := strconv.ParseUint(string(size), 10, 32)
		if err != nil || chunkSize == 0 {
			return true
		}

		if uint64(len(rest)) < chunkSize {
			return false
		}

		b = rest[chunkSize:]
	}
}

func (d *Driver) read() {
	var b []byte

	patterns := getNetconfPatterns()

	for {
		select {
		case <-d.done:
			return
		default:
		}

		rb, err := d.Channel.Read()
		if err != nil {
			d.errs <- err
		}

		b = append(b, rb...)

		if d.Channel.PromptPattern.Match(b) { //nolint: nestif
			if bytes.Contains(b, []byte("</rpc>")) {
				// we read past the input, yay this is good, but we don't care that much, we just
				// need to reset the buffer... *but* because there is a small read delay in channel
				// we can sometimes already have read past the prompt/end of the original rpc. This
				// isn't an issue in "normal" SSH operations where we don't send return until we
				// read the input off the session, but obviously can break things here, so we'll
				// use regex to split on the delim and then get only the bits after the delim and
				// update b to be just that part.
				var ss []string

				switch d.SelectedVersion {
				case V1Dot0:
					ss = patterns.v1Dot0Delim.Split(string(b), endRPCSplitLen)
				case V1Dot1:
					ss = patterns.v1Dot1Delim.Split(string(b), endRPCSplitLen)
				}

				b = []byte(ss[1])
			} else if d.SelectedVersion != V1Dot1 || v1Dot1MessageComplete(b) {
				var messageID int

				var subID int

				messageID = getID(patterns.messageID.FindSubmatch(b))

				if bytes.Contains(b, []byte("</subscription-id>")) {
					subID = getID(patterns.subscriptionID.FindSubmatch(b))
				}

				if messageID != 0 {
					d.Logger.Debugf(
						"Received message response for message ID '%d', storing", messageID,
					)

					d.storeMessage(messageID, b)
				}

				if subID != 0 {
					d.Logger.Debugf(
						"Received message response for subscription ID '%d', storing", subID,
					)

					d.storeSubscriptionMessage(subID, b)
				}

				b = nil
			}
		}

		time.Sleep(d.Channel.ReadDelay)
	}
}
