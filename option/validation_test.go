package option

import (
	"testing"

	C "github.com/sagernet/sing-box/constant"
)

func TestValidateVLESSInbound(t *testing.T) {
	valid := &VLESSInboundOptions{Users: []VLESSUser{{UUID: "550e8400-e29b-41d4-a716-446655440000"}}}
	if err := validateVLESSInbound("inbounds[0] (vless)", valid); err != nil {
		t.Fatalf("valid VLESS configuration rejected: %v", err)
	}
	if err := validateVLESSInbound("inbounds[0] (vless)", &VLESSInboundOptions{}); err == nil {
		t.Fatal("empty VLESS users were accepted")
	}
	invalid := &VLESSInboundOptions{Users: []VLESSUser{
		{UUID: "550e8400-e29b-41d4-a716-446655440000"},
		{UUID: "550e8400-e29b-41d4-a716-446655440000"},
	}}
	if err := validateVLESSInbound("inbounds[0] (vless)", invalid); err == nil {
		t.Fatal("duplicate VLESS UUIDs were accepted")
	}
}

func TestValidateCredentialsAndTLS(t *testing.T) {
	trojan := &TrojanInboundOptions{Users: []TrojanUser{{Password: ""}}}
	if err := validateTrojanInbound("inbounds[0] (trojan)", trojan); err == nil {
		t.Fatal("empty Trojan password was accepted")
	}
	trojanTLS := &TrojanInboundOptions{
		Users: []TrojanUser{{Password: "secret"}},
		InboundTLSOptionsContainer: InboundTLSOptionsContainer{
			TLS: &InboundTLSOptions{Enabled: true},
		},
	}
	if err := validateTrojanInbound("inbounds[0] (trojan)", trojanTLS); err != nil {
		t.Fatalf("Trojan with TLS was rejected: %v", err)
	}
	if err := validateTrojanInbound("inbounds[0] (trojan)", &TrojanInboundOptions{Users: []TrojanUser{{Password: "secret"}}}); err == nil {
		t.Fatal("Trojan without TLS was accepted")
	}

	anyTLS := &AnyTLSInboundOptions{Users: []AnyTLSUser{{Password: "secret"}}}
	if err := validateAnyTLSInbound("inbounds[0] (anytls)", anyTLS); err == nil {
		t.Fatal("AnyTLS without TLS was accepted")
	}

	plain := &VLESSInboundOptions{
		Users: []VLESSUser{{UUID: "550e8400-e29b-41d4-a716-446655440000"}},
		InboundTLSOptionsContainer: InboundTLSOptionsContainer{
			TLS: &InboundTLSOptions{ServerName: "example.com"},
		},
	}
	if err := validateVLESSInbound("inbounds[0] (vless)", plain); err == nil {
		t.Fatal("TLS fields with enabled=false were accepted")
	}
}

func TestValidateTUICAndBandwidth(t *testing.T) {
	valid := &TUICInboundOptions{
		Users: []TUICUser{{UUID: "550e8400-e29b-41d4-a716-446655440000", Password: "secret"}},
		InboundTLSOptionsContainer: InboundTLSOptionsContainer{
			TLS: &InboundTLSOptions{Enabled: true},
		},
	}
	if err := validateTUICInbound("inbounds[0] (tuic)", valid); err != nil {
		t.Fatalf("valid TUIC configuration rejected: %v", err)
	}
	if err := validateHysteriaInbound("inbounds[0] (hysteria)", &HysteriaInboundOptions{UpMbps: -1}); err == nil {
		t.Fatal("negative Hysteria bandwidth was accepted")
	}
}

func TestValidateV2RayTransportAndReality(t *testing.T) {
	base := &VLESSInboundOptions{
		Users: []VLESSUser{
			{UUID: "550e8400-e29b-41d4-a716-446655440000"},
		},
		Transport: &V2RayTransportOptions{Type: C.V2RayTransportTypeQUIC},
	}
	if err := validateVLESSInbound("inbounds[0] (vless)", base); err == nil {
		t.Fatal("V2Ray QUIC transport without TLS was accepted")
	}
	grpcTransport := &V2RayTransportOptions{
		Type:        C.V2RayTransportTypeGRPC,
		GRPCOptions: V2RayGRPCOptions{},
	}
	grpc := &VLESSInboundOptions{
		Users: []VLESSUser{
			{UUID: "550e8400-e29b-41d4-a716-446655440000"},
		},
		Transport: grpcTransport,
	}
	if err := validateVLESSInbound("inbounds[0] (vless)", grpc); err == nil {
		t.Fatal("gRPC without service_name was accepted")
	}
	grpcTransport.GRPCOptions.ServiceName = "a2m"
	if err := validateVLESSInbound("inbounds[0] (vless)", grpc); err != nil {
		t.Fatalf("valid gRPC transport was rejected: %v", err)
	}

	reality := &VLESSInboundOptions{
		Users: []VLESSUser{
			{UUID: "550e8400-e29b-41d4-a716-446655440000"},
		},
		InboundTLSOptionsContainer: InboundTLSOptionsContainer{
			TLS: &InboundTLSOptions{Enabled: true, Reality: &InboundRealityOptions{Enabled: true}},
		},
	}
	if err := validateVLESSInbound("inbounds[0] (vless)", reality); err == nil {
		t.Fatal("Reality without a private key or handshake was accepted")
	}
}

func TestValidateShadowTLSVersions(t *testing.T) {
	v1 := &ShadowTLSInboundOptions{
		Handshake: ShadowTLSHandshakeOptions{
			ServerOptions: ServerOptions{Server: "example.com", ServerPort: 443},
		},
	}
	if err := validateShadowTLSInbound("inbounds[0] (shadowtls)", v1); err != nil {
		t.Fatalf("valid ShadowTLS v1 configuration rejected: %v", err)
	}
	v1.Password = "must-not-be-here"
	if err := validateShadowTLSInbound("inbounds[0] (shadowtls)", v1); err == nil {
		t.Fatal("ShadowTLS v1 password was accepted")
	}
	v3 := &ShadowTLSInboundOptions{
		Version: 3,
		Users:   []ShadowTLSUser{{Password: "secret"}},
		Handshake: ShadowTLSHandshakeOptions{
			ServerOptions: ServerOptions{Server: "example.com", ServerPort: 443},
		},
	}
	if err := validateShadowTLSInbound("inbounds[0] (shadowtls)", v3); err != nil {
		t.Fatalf("valid ShadowTLS v3 configuration rejected: %v", err)
	}
}

func TestValidateSSHOutbound(t *testing.T) {
	base := &SSHOutboundOptions{
		ServerOptions: ServerOptions{Server: "ssh.example.com", ServerPort: 22},
		User:          "tunnel",
		Password:      "secret",
		HostKey:       []string{"ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIFake"},
	}
	if err := validateSSHOutbound("outbounds[0] (ssh)", base); err != nil {
		t.Fatalf("valid SSH configuration rejected: %v", err)
	}
	unsafe := *base
	unsafe.HostKey = nil
	if err := validateSSHOutbound("outbounds[0] (ssh)", &unsafe); err == nil {
		t.Fatal("SSH without host key pinning was accepted")
	}
	noAuth := *base
	noAuth.Password = ""
	if err := validateSSHOutbound("outbounds[0] (ssh)", &noAuth); err == nil {
		t.Fatal("SSH without authentication was accepted")
	}
}
