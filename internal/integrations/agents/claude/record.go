package claude

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"time"
)

// recordMark starts what "proj record" prints once it has a session on record in a project, before
// the ID of the session.
const recordMark = "recorded session "

// What "proj record" prints on the line below that. linkLine is there when it only linked the
// session, and noCheckpoint ends the line when the project has no checkpoint. Without checkpointMark
// in it, the output was cut, and does not say which of the two it was.
const (
	linkLine       = "its checkpoint is as it was"
	checkpointMark = ", checkpoint "
	noCheckpoint   = checkpointMark + "none"
)

// interruptMark starts the note that Claude Code leaves where the user interrupted a turn.
const interruptMark = "[Request interrupted by user"

// telling has what a line has one of when it changes an After: the type of what Claude says, who a
// message of the user is from, a record and an interruption.
var telling = [][]byte{[]byte(`"assistant"`), []byte(`"human"`), []byte(recordMark), []byte(interruptMark)}

// After is what a transcript has from a time on. The zero value is nothing.
type After struct {
	Sent int // how many messages the user sent

	// Recorded is whether the session put a checkpoint on record in a project, and Readme the
	// README.md of the last such project. /rex-proj-checkpoint does that once a checkpoint is written.
	// It can be a link alone where the output was cut.
	Recorded bool
	Readme   string

	Ended       bool // whether the last thing that Claude said ended a turn
	Interrupted bool // whether the user interrupted a turn
	More        bool // whether Claude went on after the turn of the record had ended
}

// logged is a line of a transcript, with what tells the progress of a session.
type logged struct {
	Type      string    `json:"type"`
	Sidechain bool      `json:"isSidechain"`
	Timestamp time.Time `json:"timestamp"`
	Message   struct {
		ID      string          `json:"id"`
		Stop    string          `json:"stop_reason"`
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

// record returns the README.md of the last project that a line says a session put a checkpoint on
// record in, or "". A record that only linked the session is none. sure is false for one that was
// cut, which can be a link.
func (l logged) record(session string) (readme string, sure bool) {
	if l.Type != "user" || l.Sidechain {
		return "", false
	}
	var parts []struct {
		Type    string          `json:"type"`
		Content json.RawMessage `json:"content"`
	}
	_ = json.Unmarshal(l.Message.Content, &parts)
	for _, part := range parts {
		if part.Type != "tool_result" {
			continue
		}
		for _, text := range textsOf(part.Content) {
			lines := append(strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n"), "")
			for i, line := range lines {
				rest, is := strings.CutPrefix(line, recordMark+session+" (")
				// The name of a folder can have ") in " too, but no slash.
				at := strings.LastIndex(rest, ") in /")
				if !is || at < 0 {
					continue
				}
				below := lines[i+1]
				whole := strings.Contains(below, checkpointMark)
				if below == linkLine || strings.HasSuffix(below, noCheckpoint) || sure && !whole {
					continue
				}
				readme, sure = rest[at+len(") in "):], whole
			}
		}
	}
	return readme, sure
}

// textsOf returns the texts of a message or of the result of a tool, which is one text or parts.
func textsOf(content json.RawMessage) []string {
	var one string
	if json.Unmarshal(content, &one) == nil {
		return []string{one}
	}
	var parts []struct {
		Text string `json:"text"`
	}
	_ = json.Unmarshal(content, &parts)
	texts := make([]string, len(parts))
	for i, part := range parts {
		texts[i] = part.Text
	}
	return texts
}

// interrupted reports whether a line is the note that Claude Code leaves where the user
// interrupted a turn.
func (l logged) interrupted() bool {
	if l.Type != "user" || l.Sidechain {
		return false
	}
	for _, text := range textsOf(l.Message.Content) {
		if strings.HasPrefix(text, interruptMark) {
			return true
		}
	}
	return false
}

// LastRecord returns when a session last put a checkpoint on record in a project, and the README.md
// of that project. Both are zero for a session that never did, or whose records were all cut.
func LastRecord(session string) (at time.Time, readme string, err error) {
	f, size, err := openTranscript(session)
	if err != nil {
		return time.Time{}, "", err
	}
	defer f.Close()
	mark := []byte(recordMark)
	searchBack(f, 0, size, len(mark), func(text []byte) int { return lastIndex(text, mark) }, func(line []byte) bool {
		var l logged
		if json.Unmarshal(line, &l) == nil {
			if file, sure := l.record(session); sure {
				at, readme = l.Timestamp, file
			}
		}
		return readme != ""
	})
	return at, readme, nil
}

// WhatCameAfter returns what the transcript of a session has from a time on.
func WhatCameAfter(session string, at time.Time) (After, error) {
	f, size, err := openTranscript(session)
	if err != nil {
		return After{}, err
	}
	defer f.Close()
	for length := int64(1 << 18); ; length *= 4 {
		start := max(0, size-length)
		tail := make([]byte, size-start)
		if _, err := f.ReadAt(tail, start); err != nil && !errors.Is(err, io.EOF) {
			return After{}, err
		}
		if start > 0 {
			_, tail, _ = bytes.Cut(tail, []byte("\n")) // the first line is most likely cut
		}
		if after, whole := readAfter(tail, session, at); whole || start == 0 {
			return after, nil
		}
	}
}

// readAfter reads what the end of a transcript has from a time on. whole is false when that can
// start before those lines.
func readAfter(lines []byte, session string, at time.Time) (after After, whole bool) {
	ended := "" // the ID of the message that ended the turn of the record
	for line := range bytes.Lines(lines) {
		// Most of a transcript is what tools gave back, which takes long to decode.
		if !slices.ContainsFunc(telling, func(word []byte) bool { return bytes.Contains(line, word) }) {
			continue
		}
		var l logged
		if json.Unmarshal(line, &l) != nil || l.Timestamp.IsZero() {
			continue
		}
		if l.Timestamp.Before(at) {
			whole = true
			continue
		}
		if !readSent(line).IsZero() {
			after.Sent++
			after.Ended = false
		}
		if readme, _ := l.record(session); readme != "" {
			after.Recorded, after.Readme, ended = true, readme, ""
		}
		after.Interrupted = after.Interrupted || l.interrupted()
		if l.Type != "assistant" || l.Sidechain {
			continue
		}
		after.More = after.More || ended != "" && l.Message.ID != ended
		after.Ended = l.Message.Stop == "end_turn"
		if after.Ended && after.Recorded && ended == "" {
			ended = l.Message.ID
		}
	}
	return after, whole
}

// openTranscript opens the transcript of a session, and returns its size.
func openTranscript(session string) (*os.File, int64, error) {
	path, err := transcript(session)
	if err != nil {
		return nil, 0, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, 0, err
	}
	return f, info.Size(), nil
}
