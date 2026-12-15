package serverbrowser

import (
	"context"
	"openpak/wfc-common/common"
	"openpak/wfc-common/wfcapi"
	"sync"
	"testing"
	"time"
)

func TestSendMessageRequestEnforcesLinkedCaller(t *testing.T) {
	t.Setenv("WFC_LINK_FIRST", "1")
	beforeGPCM := gpcmSessions
	beforeSend := sendClientMessageFn
	defer func() {
		gpcmSessions = beforeGPCM
		sendClientMessageFn = beforeSend
		linkedIPs = nil
		linkedIPsUntil = time.Time{}
	}()

	gpcmSessions = func(ctx context.Context) ([]wfcapi.Session, error) {
		return []wfcapi.Session{
			{Login: wfcapi.Login{GPPublicIP: "198.51.100.1:5000"}},
			{Login: wfcapi.Login{GPPublicIP: "198.51.100.2:5000", Unlinked: true}},
		}, nil
	}
	linkedIPs, linkedIPsUntil = nil, time.Time{}

	var mu sync.Mutex
	var calls int
	done := make(chan struct{}, 2)
	sendClientMessageFn = func(ip string, search uint64, packet []byte) {
		mu.Lock()
		calls++
		mu.Unlock()
		done <- struct{}{}
	}

	pkt := []byte{0x00, 0x13, SendMessageRequest, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0xfd, 0xfc, 0, 0, 0, 0, 1, 2, 3, 4}

	// Short packet must not panic or send.
	handleSendMessageRequest("test", 1, "198.51.100.1:30000", []byte{0x00, 0x05, SendMessageRequest, 1, 2})

	// Unlinked / unknown addresses must be refused.
	handleSendMessageRequest("test", 1, "198.51.100.2:30000", pkt)
	handleSendMessageRequest("test", 1, "203.0.113.99:30000", pkt)

	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	if calls != 0 {
		t.Fatalf("unlinked caller was allowed to send %d messages", calls)
	}
	mu.Unlock()

	// Linked address must succeed.
	handleSendMessageRequest("test", 1, "198.51.100.1:30000", pkt)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("linked caller message was not forwarded")
	}
}

func TestFilterServersNATCompatibility(t *testing.T) {
	callerIP, _ := common.IPFormatToString("198.51.100.10:27900")
	otherIP1, _ := common.IPFormatToString("198.51.100.21:27900")
	otherIP2, _ := common.IPFormatToString("198.51.100.22:27900")
	otherIP3, _ := common.IPFormatToString("198.51.100.23:27900")
	otherIP4, _ := common.IPFormatToString("198.51.100.24:27900")

	baseRow := func(pid, ip, nat string) map[string]string {
		return map[string]string{
			"gamename":      "mariokartwii",
			"+deviceauth":   "1",
			"dwc_mver":      "90",
			"dwc_pid":       pid,
			"dwc_hoststate": "2",
			"publicip":      ip,
			"+natclass":     nat,
		}
	}

	rows := []map[string]string{
		baseRow("100", callerIP, common.NATClassStrict),   // caller itself
		baseRow("201", otherIP1, common.NATClassOpen),     // open -> compatible
		baseRow("202", otherIP2, common.NATClassModerate), // strict x moderate -> filtered
		baseRow("203", otherIP3, common.NATClassStrict),   // strict x strict -> filtered
		baseRow("204", otherIP4, ""),                      // unknown -> fail-open (compatible)
		baseRow("205", callerIP, common.NATClassStrict),   // same LAN -> compatible
	}

	expr := "dwc_mver = 90 and dwc_pid != 100"
	nat := callerNATClass(rows, "mariokartwii", expr, callerIP)
	if nat != common.NATClassStrict {
		t.Fatalf("callerNATClass = %q, want strict", nat)
	}

	got := filterServersWithNAT("test", rows, "mariokartwii", expr, callerIP, nat)
	gotPIDs := map[string]bool{}
	for _, r := range got {
		gotPIDs[r["dwc_pid"]] = true
	}

	for _, want := range []string{"201", "204", "205"} {
		if !gotPIDs[want] {
			t.Errorf("expected compatible room PID %s to be included, got %v", want, gotPIDs)
		}
	}
	for _, reject := range []string{"100", "202", "203"} {
		if gotPIDs[reject] {
			t.Errorf("expected incompatible/self room PID %s to be excluded, got %v", reject, gotPIDs)
		}
	}
}
