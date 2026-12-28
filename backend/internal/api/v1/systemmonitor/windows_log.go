package systemmonitor

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
)

const (
	windowsLogName       = "System"
	windowsLogBatchSize  = 500
	windowsLogHistoryAge = 7 * 24 * time.Hour
	windowsLogTimeLayout = "2006-01-02T15:04:05.000Z"
	suspensionTolerance  = 10 * time.Second
	kernelPowerProvider  = "Microsoft-Windows-Kernel-Power"
)

var errUnreadableSystemLog = errors.New("system log answered in an unexpected format")

// windowsLogReader reads the Windows System log through wevtutil.
type windowsLogReader struct {
	runQuery func(ctx context.Context, arguments ...string) ([]byte, error)
}

type windowsLogXML struct {
	Events []windowsEventXML `xml:"Event"`
}

type windowsEventXML struct {
	System struct {
		Provider struct {
			Name string `xml:"Name,attr"`
		} `xml:"Provider"`
		EventID     int `xml:"EventID"`
		Level       int `xml:"Level"`
		TimeCreated struct {
			SystemTime time.Time `xml:"SystemTime,attr"`
		} `xml:"TimeCreated"`
		RecordID int64 `xml:"EventRecordID"`
	} `xml:"System"`
	Data    []string `xml:"EventData>Data"`
	Message string   `xml:"RenderingInfo>Message"`
}

func (reader *windowsLogReader) ReadAfter(ctx context.Context, recordID int64) ([]SystemLogEvent, error) {
	filter := fmt.Sprintf(
		"*[System[(Level=1 or Level=2 or Level=3 or Provider[@Name='%s']) and EventRecordID > %d and TimeCreated[timediff(@SystemTime) <= %d]]]",
		kernelPowerProvider, recordID, windowsLogHistoryAge.Milliseconds())
	return reader.query(ctx, filter, windowsLogBatchSize, false)
}

func (reader *windowsLogReader) LatestRecordID(ctx context.Context) (int64, error) {
	events, err := reader.query(ctx, "*", 1, true)
	if err != nil || len(events) == 0 {
		return 0, err
	}
	return events[0].RecordID, nil
}

func (reader *windowsLogReader) WasSuspendedBetween(ctx context.Context, start time.Time, end time.Time) (bool, error) {
	filter := fmt.Sprintf(
		"*[System[Provider[@Name='%s'] and (EventID=42 or EventID=107 or EventID=506 or EventID=507) and TimeCreated[@SystemTime >= '%s' and @SystemTime <= '%s']]]",
		kernelPowerProvider,
		start.Add(-suspensionTolerance).UTC().Format(windowsLogTimeLayout),
		end.Add(suspensionTolerance).UTC().Format(windowsLogTimeLayout))
	events, err := reader.query(ctx, filter, 1, false)
	return len(events) > 0, err
}

func (reader *windowsLogReader) query(ctx context.Context, filter string, maxEvents int, isNewestFirst bool) ([]SystemLogEvent, error) {
	answer, err := reader.runQuery(ctx, "qe", windowsLogName,
		"/q:"+filter,
		fmt.Sprintf("/c:%d", maxEvents),
		fmt.Sprintf("/rd:%t", isNewestFirst),
		"/f:RenderedXml", "/e:Events", "/uni:true")
	if err != nil {
		return nil, err
	}
	return parseWindowsLog(answer)
}

func parseWindowsLog(answer []byte) ([]SystemLogEvent, error) {
	documentText := strings.TrimSpace(strings.Map(dropControlCharacters, decodeWindowsText(answer)))
	if documentText == "" {
		return nil, nil
	}
	var document windowsLogXML
	if err := newDecodedXMLReader(documentText).Decode(&document); err != nil {
		return nil, fmt.Errorf("%w: %w", errUnreadableSystemLog, err)
	}
	events := make([]SystemLogEvent, 0, len(document.Events))
	for _, event := range document.Events {
		events = append(events, SystemLogEvent{
			RecordID:   event.System.RecordID,
			Provider:   event.System.Provider.Name,
			EventID:    event.System.EventID,
			Level:      event.System.Level,
			OccurredAt: event.System.TimeCreated.SystemTime,
			Device:     deviceNamedIn(event.Data),
			Message:    strings.TrimSpace(event.Message),
		})
	}
	return events, nil
}

// newDecodedXMLReader ignores the encoding the document declares, because the
// text was already converted to UTF-8.
func newDecodedXMLReader(documentText string) *xml.Decoder {
	decoder := xml.NewDecoder(strings.NewReader(documentText))
	decoder.CharsetReader = func(_ string, decodedText io.Reader) (io.Reader, error) { return decodedText, nil }
	return decoder
}

func deviceNamedIn(eventData []string) string {
	for _, field := range eventData {
		if strings.HasPrefix(field, `\Device\`) || strings.HasPrefix(field, `\\?\`) {
			return field
		}
	}
	return ""
}

func decodeWindowsText(answer []byte) string {
	isUTF16 := bytes.HasPrefix(answer, []byte{0xFF, 0xFE}) || (len(answer) > 1 && answer[1] == 0)
	if !isUTF16 {
		return string(bytes.TrimPrefix(answer, []byte{0xEF, 0xBB, 0xBF}))
	}
	answer = bytes.TrimPrefix(answer, []byte{0xFF, 0xFE})
	codeUnits := make([]uint16, len(answer)/2)
	for index := range codeUnits {
		codeUnits[index] = binary.LittleEndian.Uint16(answer[index*2:])
	}
	return string(utf16.Decode(codeUnits))
}

func dropControlCharacters(character rune) rune {
	if unicode.IsControl(character) && character != '\n' && character != '\t' && character != '\r' {
		return -1
	}
	return character
}
