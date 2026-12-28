package systemmonitor

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"testing"
	"time"
)

type networkFixture struct {
	recorderFixture
	probe   *scriptedProbe
	watch   *networkWatch
	sources *sourceRegistry
}

func newNetworkFixture(t *testing.T) networkFixture {
	t.Helper()
	recorder := newRecorderFixture(t)
	probe := &scriptedProbe{interfaceName: "eth0", isLinkUp: true, isGatewayUp: true}
	sources := newSourceRegistry()
	return networkFixture{recorder, probe, newNetworkWatch(probe, recorder.recorder, sources), sources}
}

func (fixture networkFixture) checkGateway(times int) {
	for range times {
		startedAt := fixture.clock.advance(gatewayCheckInterval)
		fixture.watch.checkGateway(context.Background(), startedAt, fixture.clock.now)
	}
}

func TestLinkLossIsRecordedWithItsDuration(t *testing.T) {
	fixture := newNetworkFixture(t)
	fixture.watch.checkLink(fixture.clock.now())
	fixture.probe.isLinkUp = false
	fixture.probe.interfaceErr = errors.New("no route")
	lostAt := fixture.clock.advance(time.Second)
	fixture.watch.checkLink(lostAt)
	fixture.checkGateway(5)
	fixture.probe.isLinkUp = true
	fixture.probe.interfaceErr = nil
	fixture.watch.checkLink(lostAt.Add(15 * time.Second))
	fixture.recorder.Flush()

	saved := fixture.repository.saved(KindLinkDown)
	if len(saved) != 1 || saved[0].incident.Component != "eth0" || saved[0].incident.EndedAt.Sub(lostAt) != 15*time.Second {
		t.Fatalf("unexpected link incidents: %+v", saved)
	}
	if isolated := fixture.repository.saved(KindNetworkIsolated); len(isolated) != 0 {
		t.Fatalf("a link loss must not be an isolation, got %d", len(isolated))
	}
}

func TestSilentRouterWithLinkIsAnIsolatedNetwork(t *testing.T) {
	fixture := newNetworkFixture(t)
	fixture.watch.checkLink(fixture.clock.now())
	fixture.checkGateway(1)
	fixture.probe.isGatewayUp = false
	fixture.checkGateway(2)
	fixture.recorder.Flush()
	if isolated := fixture.repository.saved(KindNetworkIsolated); len(isolated) != 0 {
		t.Fatal("two failures are not enough")
	}

	fixture.checkGateway(1)
	fixture.probe.isGatewayUp = true
	fixture.checkGateway(1)
	fixture.recorder.Flush()

	isolated := fixture.repository.saved(KindNetworkIsolated)
	if len(isolated) != 1 || isolated[0].incident.EndedAt.Sub(isolated[0].incident.StartedAt) != 3*gatewayCheckInterval {
		t.Fatalf("unexpected isolation: %+v", isolated)
	}
	if len(fixture.repository.saved(KindLinkDown)) != 0 {
		t.Fatal("an isolation must not be a link loss")
	}
}

func TestFreezeDiscardsTheGatewayChecksItInterrupted(t *testing.T) {
	fixture := newNetworkFixture(t)
	fixture.watch.checkLink(fixture.clock.now())
	fixture.checkGateway(1)
	fixture.probe.isGatewayUp = false
	fixture.checkGateway(2)
	fixture.clock.advance(12 * time.Second)
	fixture.checkGateway(1)
	fixture.recorder.Flush()

	if isolated := fixture.repository.saved(KindNetworkIsolated); len(isolated) != 0 {
		t.Fatalf("the freeze must explain the silence, got %d", len(isolated))
	}
}

func TestRouterThatNeverAnsweredIsAnUnavailableSource(t *testing.T) {
	fixture := newNetworkFixture(t)
	fixture.probe.isGatewayUp = false
	fixture.checkGateway(6)
	if reason := fixture.sources.unavailableReason(sourceGateway); reason != "SYSTEM_MONITOR_SOURCE_GATEWAY_SILENT" {
		t.Fatalf("unexpected reason %q", reason)
	}
	fixture.probe.gatewayErr = errNoDefaultGateway
	fixture.checkGateway(1)
	if reason := fixture.sources.unavailableReason(sourceGateway); reason != "SYSTEM_MONITOR_SOURCE_NO_GATEWAY" {
		t.Fatalf("unexpected reason %q", reason)
	}
}

func TestLinkSourceTellsWhyItIsUnavailable(t *testing.T) {
	fixture := newNetworkFixture(t)
	fixture.probe.linkErr = errors.New("denied")
	fixture.watch.checkLink(testEpoch)
	if reason := fixture.sources.unavailableReason(sourceNetworkLink); reason != "SYSTEM_MONITOR_SOURCE_READ_FAILED" {
		t.Fatalf("unexpected reason %q", reason)
	}

	withoutInterface := newNetworkFixture(t)
	withoutInterface.probe.interfaceErr = errNoActiveInterface
	withoutInterface.watch.checkLink(testEpoch)
	if reason := withoutInterface.sources.unavailableReason(sourceNetworkLink); reason != "SYSTEM_MONITOR_SOURCE_NO_NETWORK_INTERFACE" {
		t.Fatalf("unexpected reason %q", reason)
	}
}

func TestHostProbeTreatsARefusedConnectionAsAnAnswer(t *testing.T) {
	dialByAnswer := map[string]func(context.Context, string, string) (net.Conn, error){
		"refused": func(context.Context, string, string) (net.Conn, error) {
			return nil, &net.OpError{Op: "dial", Err: errConnectionRefused}
		},
		"accepted": func(context.Context, string, string) (net.Conn, error) {
			clientSide, serverSide := net.Pipe()
			_ = serverSide.Close()
			return clientSide, nil
		},
		"silent": func(context.Context, string, string) (net.Conn, error) { return nil, context.DeadlineExceeded },
	}
	for answer, dial := range dialByAnswer {
		probe := newHostNetworkProbe()
		probe.lookUpGateway = func(context.Context) (netip.Addr, error) { return netip.MustParseAddr("192.0.2.1"), nil }
		probe.dial = dial
		isReachable, err := probe.IsGatewayReachable(context.Background())
		if err != nil || isReachable != (answer != "silent") {
			t.Errorf("%s: got %t %v", answer, isReachable, err)
		}
	}
}

func TestHostProbeKeepsTheLastKnownGateway(t *testing.T) {
	probe := newHostNetworkProbe()
	probe.lookUpGateway = func(context.Context) (netip.Addr, error) { return netip.Addr{}, errNoDefaultGateway }
	if _, err := probe.IsGatewayReachable(context.Background()); !errors.Is(err, errNoDefaultGateway) {
		t.Fatalf("unexpected error %v", err)
	}
	probe.gateway = netip.MustParseAddr("192.0.2.1")
	if gateway, err := probe.currentGateway(context.Background()); err != nil || gateway != probe.gateway {
		t.Fatalf("expected the previous gateway, got %v %v", gateway, err)
	}
}

func TestHostProbeReadsTheLinkFlag(t *testing.T) {
	probe := newHostNetworkProbe()
	for name, flags := range map[string]net.Flags{"up": net.FlagUp | net.FlagRunning, "down": net.FlagUp} {
		probe.interfaceByName = func(string) (*net.Interface, error) { return &net.Interface{Flags: flags}, nil }
		if isLinkUp, err := probe.IsLinkUp("eth0"); err != nil || isLinkUp != (name == "up") {
			t.Fatalf("%s: got %t %v", name, isLinkUp, err)
		}
	}
	probe.interfaceByName = net.InterfaceByName
	if isLinkUp, err := probe.IsLinkUp("no-such-interface"); err != nil || isLinkUp {
		t.Fatalf("a removed adapter has no link, got %t %v", isLinkUp, err)
	}
}

func TestInterfaceNameOwningFindsTheLoopback(t *testing.T) {
	if name, err := interfaceNameOwning(net.IPv4(127, 0, 0, 1)); err != nil || name == "" {
		t.Fatalf("got %q %v", name, err)
	}
	if _, err := interfaceNameOwning(net.IPv4(203, 0, 113, 9)); !errors.Is(err, errNoActiveInterface) {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestDefaultGatewayIsReadFromTheRouteTables(t *testing.T) {
	windowsTable := "\r\nRotas ativas:\r\nEndereço de rede  Máscara  Ender. gateway  Interface  Custo\r\n          0.0.0.0          0.0.0.0      192.168.18.1     192.168.18.2     25\r\n"
	if gateway, err := parseWindowsDefaultGateway(windowsTable); err != nil || gateway.String() != "192.168.18.1" {
		t.Fatalf("got %v %v", gateway, err)
	}
	linuxTable := "Iface\tDestination\tGateway\tFlags\neth0\t0011A8C0\t00000000\t0001\neth0\t00000000\t0112A8C0\t0003\n"
	if gateway, err := parseLinuxDefaultGateway(linuxTable); err != nil || gateway.String() != "192.168.18.1" {
		t.Fatalf("got %v %v", gateway, err)
	}
	if _, err := parseWindowsDefaultGateway(""); !errors.Is(err, errNoDefaultGateway) {
		t.Fatalf("unexpected error %v", err)
	}
	if _, err := parseLinuxDefaultGateway("header\n"); !errors.Is(err, errNoDefaultGateway) {
		t.Fatalf("unexpected error %v", err)
	}
}
