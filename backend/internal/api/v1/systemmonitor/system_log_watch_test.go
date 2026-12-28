package systemmonitor

import (
	"context"
	"encoding/binary"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

const windowsLogSample = `<?xml version="1.0" encoding="utf-16"?><Events>
<Event xmlns='http://schemas.microsoft.com/win/2004/08/events/event'><System><Provider Name='disk'/><EventID Qualifiers='49156'>7</EventID><Level>2</Level><TimeCreated SystemTime='2026-12-28T16:59:50.1234567Z'/><EventRecordID>101</EventRecordID></System><EventData><Data>\Device\Harddisk1\DR1</Data><Binary>030080</Binary></EventData><RenderingInfo Culture='pt-BR'><Message>O dispositivo, \Device\Harddisk1\DR1, tem um bloco defeituoso.</Message></RenderingInfo></Event>
<Event xmlns='http://schemas.microsoft.com/win/2004/08/events/event'><System><Provider Name='e1dexpress'/><EventID>27</EventID><Level>3</Level><TimeCreated SystemTime='2026-12-28T16:59:55Z'/><EventRecordID>102</EventRecordID></System><RenderingInfo Culture='pt-BR'><Message>Intel(R) Ethernet
 Network link is disconnected.</Message></RenderingInfo></Event>
<Event xmlns='http://schemas.microsoft.com/win/2004/08/events/event'><System><Provider Name='Service Control Manager'/><EventID>7000</EventID><Level>2</Level><TimeCreated SystemTime='2026-12-28T16:59:56Z'/><EventRecordID>103</EventRecordID></System></Event>
</Events>`

func encodeUTF16(text string) []byte {
	encoded := []byte{0xFF, 0xFE}
	for _, codeUnit := range utf16.Encode([]rune(text)) {
		encoded = binary.LittleEndian.AppendUint16(encoded, codeUnit)
	}
	return encoded
}

func TestParseWindowsLogReadsUTF16AndUTF8(t *testing.T) {
	for encoding, answer := range map[string][]byte{"utf16": encodeUTF16(windowsLogSample), "utf8": []byte(windowsLogSample)} {
		events, err := parseWindowsLog(answer)
		if err != nil || len(events) != 3 {
			t.Fatalf("%s: got %d events, %v", encoding, len(events), err)
		}
		diskEvent := events[0]
		if diskEvent.RecordID != 101 || diskEvent.EventID != 7 || diskEvent.Device != `\Device\Harddisk1\DR1` || diskEvent.OccurredAt.Year() != 2026 {
			t.Fatalf("%s: unexpected event %+v", encoding, diskEvent)
		}
		if !strings.Contains(diskEvent.Message, "bloco defeituoso") {
			t.Fatalf("%s: unexpected message %q", encoding, diskEvent.Message)
		}
	}
}

func TestParseWindowsLogHandlesEmptyAndBrokenAnswers(t *testing.T) {
	if events, err := parseWindowsLog(nil); err != nil || len(events) != 0 {
		t.Fatalf("got %v %v", events, err)
	}
	if _, err := parseWindowsLog([]byte("<Events><Event>")); !errors.Is(err, errUnreadableSystemLog) {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestWindowsLogReaderBuildsItsQueries(t *testing.T) {
	var lastArguments []string
	reader := &windowsLogReader{runQuery: func(_ context.Context, arguments ...string) ([]byte, error) {
		lastArguments = arguments
		return []byte(windowsLogSample), nil
	}}
	if _, err := reader.ReadAfter(context.Background(), 88); err != nil || !strings.Contains(strings.Join(lastArguments, " "), "EventRecordID > 88") {
		t.Fatalf("unexpected query %v %v", lastArguments, err)
	}
	if latest, err := reader.LatestRecordID(context.Background()); err != nil || latest != 101 {
		t.Fatalf("got %d %v", latest, err)
	}
	wasSuspended, err := reader.WasSuspendedBetween(context.Background(), testEpoch, testEpoch.Add(time.Minute))
	if err != nil || !wasSuspended || !strings.Contains(strings.Join(lastArguments, " "), "2026-12-28T16:59:50.000Z") {
		t.Fatalf("unexpected suspension query %v %v", lastArguments, err)
	}
}

type scriptedLogReader struct {
	events       []SystemLogEvent
	err          error
	wasSuspended bool
	readAfter    []int64
}

func (reader *scriptedLogReader) ReadAfter(_ context.Context, recordID int64) ([]SystemLogEvent, error) {
	reader.readAfter = append(reader.readAfter, recordID)
	newEvents := []SystemLogEvent{}
	for _, event := range reader.events {
		if event.RecordID > recordID {
			newEvents = append(newEvents, event)
		}
	}
	return newEvents, reader.err
}

func (reader *scriptedLogReader) LatestRecordID(context.Context) (int64, error) {
	if len(reader.events) == 0 {
		return 0, reader.err
	}
	return reader.events[len(reader.events)-1].RecordID, reader.err
}

func (reader *scriptedLogReader) WasSuspendedBetween(context.Context, time.Time, time.Time) (bool, error) {
	return reader.wasSuspended, reader.err
}

func newSystemLogFixture(t *testing.T) (recorderFixture, *scriptedLogReader, *systemLogWatch) {
	t.Helper()
	fixture := newRecorderFixture(t)
	events, err := parseWindowsLog([]byte(windowsLogSample))
	if err != nil {
		t.Fatal(err)
	}
	reader := &scriptedLogReader{events: events}
	return fixture, reader, &systemLogWatch{
		reader: reader, repository: fixture.repository, recorder: fixture.recorder,
		sources: newSourceRegistry(), now: fixture.clock.now,
	}
}

func TestDiskEventBecomesAnIncidentOnlyOnce(t *testing.T) {
	fixture, _, watch := newSystemLogFixture(t)
	watch.poll(context.Background())
	watch.poll(context.Background())

	diskIncidents := fixture.repository.saved(KindDiskError)
	if len(diskIncidents) != 1 || diskIncidents[0].incident.OccurrenceCount != 1 || diskIncidents[0].incident.Component != `\Device\Harddisk1\DR1` {
		t.Fatalf("unexpected disk incidents %+v", diskIncidents)
	}
	if len(fixture.notifier.sent) != 1 {
		t.Fatalf("expected one notification, got %d", len(fixture.notifier.sent))
	}
	if fixture.repository.state.LastEventRecordID != 103 {
		t.Fatalf("unexpected last record %d", fixture.repository.state.LastEventRecordID)
	}
}

func TestLinkEventCreatesAnIncidentUnlessOneAlreadyExists(t *testing.T) {
	fixture, _, watch := newSystemLogFixture(t)
	watch.poll(context.Background())
	if saved := fixture.repository.saved(KindLinkDown); len(saved) != 1 || saved[0].evidence[0].Source != "e1dexpress 27" {
		t.Fatalf("unexpected link incidents %+v", saved)
	}

	known, _, knownWatch := newSystemLogFixture(t)
	known.repository.hasLinkIncident = true
	knownWatch.poll(context.Background())
	if saved := known.repository.saved(KindLinkDown); len(saved) != 0 {
		t.Fatalf("the existing incident should be enough, got %d", len(saved))
	}
	if len(known.repository.attachedEvidence) != 2 {
		t.Fatalf("disk and network events should become evidence, got %d", len(known.repository.attachedEvidence))
	}
}

func TestDatabaseOutageDoesNotLoseSystemLogEvents(t *testing.T) {
	fixture, _, watch := newSystemLogFixture(t)
	fixture.repository.setDown(true)
	for range systemLogFailuresAllowed + 1 {
		watch.poll(context.Background())
	}
	if watch.isDisabled() || watch.lastRecordID != 0 {
		t.Fatalf("a database outage must not disable the source nor advance it: %d", watch.lastRecordID)
	}
	fixture.repository.setDown(false)
	watch.poll(context.Background())
	if saved := fixture.repository.saved(KindDiskError); len(saved) != 1 || saved[0].incident.OccurrenceCount != 1 {
		t.Fatalf("unexpected disk incidents %+v", saved)
	}
}

func TestSystemLogSourceIsTurnedOffAfterRepeatedFailures(t *testing.T) {
	_, reader, watch := newSystemLogFixture(t)
	reader.err = errors.New("access denied")
	for range systemLogFailuresAllowed {
		watch.poll(context.Background())
	}
	if !watch.isDisabled() || watch.sources.unavailableReason(sourceSystemLog) != "SYSTEM_MONITOR_SOURCE_READ_FAILED" {
		t.Fatal("the source should be disabled and shown as unavailable")
	}
}

func TestClearedSystemLogIsReadFromTheStart(t *testing.T) {
	_, reader, watch := newSystemLogFixture(t)
	watch.lastRecordID = 9000
	watch.poll(context.Background())
	if len(reader.readAfter) != 1 || reader.readAfter[0] != 0 {
		t.Fatalf("unexpected reads %v", reader.readAfter)
	}
}

func TestFullBatchContinuesFromItsLastEvent(t *testing.T) {
	fullBatch := make([]SystemLogEvent, windowsLogBatchSize)
	fullBatch[windowsLogBatchSize-1].RecordID = 700
	if next := nextRecordID(fullBatch, 5000); next != 700 {
		t.Fatalf("got %d", next)
	}
	if next := nextRecordID(nil, 5000); next != 5000 {
		t.Fatalf("got %d", next)
	}
}

func TestEventSubjects(t *testing.T) {
	expectedByEvent := map[eventSubject]SystemLogEvent{
		subjectPower:      {Provider: "Microsoft-Windows-Kernel-Power", EventID: 41},
		subjectIrrelevant: {Provider: "Microsoft-Windows-Kernel-Power", EventID: 172},
		subjectHardware:   {Provider: "Microsoft-Windows-WHEA-Logger"},
		subjectDisk:       {Provider: "storahci"},
		subjectNetwork:    {Provider: "Microsoft-Windows-NDIS"},
	}
	for expected, event := range expectedByEvent {
		if subject := event.subject(); subject != expected {
			t.Fatalf("%s %d: got %q", event.Provider, event.EventID, subject)
		}
	}
	if subject := (SystemLogEvent{Provider: "EventLog"}).subject(); subject != subjectPower {
		t.Fatalf("got %q", subject)
	}
	if description := (SystemLogEvent{Provider: "disk", EventID: 11}).evidence().Description; description != "disk 11" {
		t.Fatalf("got %q", description)
	}
}
