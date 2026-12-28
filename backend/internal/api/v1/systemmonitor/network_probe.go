package systemmonitor

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"sync"
	"time"
)

const (
	routeLookupAddress     = "192.0.2.1:9"
	gatewayAddressLifetime = time.Minute
)

var (
	errNoActiveInterface = errors.New("no active network interface")
	errNoDefaultGateway  = errors.New("no default gateway")
	gatewayPorts         = []string{"53", "80"}
)

// hostNetworkProbe reads the network of the machine KuraNAS runs on.
type hostNetworkProbe struct {
	lookUpGateway func(ctx context.Context) (netip.Addr, error)
	dial          func(ctx context.Context, network string, address string) (net.Conn, error)

	mu              sync.Mutex
	gateway         netip.Addr
	gatewayFoundAt  time.Time
	interfaceByName func(name string) (*net.Interface, error)
}

func newHostNetworkProbe() *hostNetworkProbe {
	return &hostNetworkProbe{
		lookUpGateway:   lookUpDefaultGateway,
		dial:            (&net.Dialer{}).DialContext,
		interfaceByName: net.InterfaceByName,
	}
}

// ActiveInterfaceName returns the interface the default route goes through. The
// UDP dial only consults the routing table; nothing is sent.
func (probe *hostNetworkProbe) ActiveInterfaceName() (string, error) {
	connection, err := net.Dial("udp4", routeLookupAddress)
	if err != nil {
		return "", err
	}
	defer connection.Close()
	localAddress, isUDP := connection.LocalAddr().(*net.UDPAddr)
	if !isUDP {
		return "", errNoActiveInterface
	}
	return interfaceNameOwning(localAddress.IP)
}

func interfaceNameOwning(localIP net.IP) (string, error) {
	hostInterfaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}
	for _, hostInterface := range hostInterfaces {
		addresses, err := hostInterface.Addrs()
		if err != nil {
			continue
		}
		for _, address := range addresses {
			network, isNetwork := address.(*net.IPNet)
			if isNetwork && network.IP.Equal(localIP) {
				return hostInterface.Name, nil
			}
		}
	}
	return "", errNoActiveInterface
}

func (probe *hostNetworkProbe) IsLinkUp(interfaceName string) (bool, error) {
	hostInterface, err := probe.interfaceByName(interfaceName)
	if err != nil {
		var operationError *net.OpError
		if errors.As(err, &operationError) {
			return false, nil
		}
		return false, err
	}
	return hostInterface.Flags&net.FlagRunning != 0, nil
}

// IsGatewayReachable opens a TCP connection to the router. A refused connection
// also proves it is there; only silence means unreachable.
func (probe *hostNetworkProbe) IsGatewayReachable(ctx context.Context) (bool, error) {
	gateway, err := probe.currentGateway(ctx)
	if err != nil {
		return false, err
	}
	answers := make(chan bool, len(gatewayPorts))
	for _, port := range gatewayPorts {
		go func() {
			answers <- probe.isAnswering(ctx, net.JoinHostPort(gateway.String(), port))
		}()
	}
	for range gatewayPorts {
		if <-answers {
			return true, nil
		}
	}
	return false, nil
}

func (probe *hostNetworkProbe) isAnswering(ctx context.Context, address string) bool {
	connection, err := probe.dial(ctx, "tcp4", address)
	if err == nil {
		_ = connection.Close()
		return true
	}
	return errors.Is(err, errConnectionRefused)
}

func (probe *hostNetworkProbe) currentGateway(ctx context.Context) (netip.Addr, error) {
	probe.mu.Lock()
	defer probe.mu.Unlock()

	if probe.gateway.IsValid() && time.Since(probe.gatewayFoundAt) < gatewayAddressLifetime {
		return probe.gateway, nil
	}
	gateway, err := probe.lookUpGateway(ctx)
	if err != nil {
		if probe.gateway.IsValid() {
			return probe.gateway, nil
		}
		return netip.Addr{}, err
	}
	probe.gateway, probe.gatewayFoundAt = gateway, time.Now()
	return gateway, nil
}
