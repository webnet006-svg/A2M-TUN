package option

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/gofrs/uuid/v5"
	C "github.com/sagernet/sing-box/constant"
	E "github.com/sagernet/sing/common/exceptions"
)

// validateInboundOptions contains semantic checks that cannot be expressed by
// the JSON schema alone. Keep protocol-specific rules here so configuration is
// rejected before a service or listener is created.
func validateInboundOptions(path, protocol string, options any) error {
	switch value := options.(type) {
	case *VLESSInboundOptions:
		return validateVLESSInbound(path, value)
	case VLESSInboundOptions:
		return validateVLESSInbound(path, &value)
	case *VMessInboundOptions:
		return validateVMessInbound(path, value)
	case VMessInboundOptions:
		return validateVMessInbound(path, &value)
	case *TrojanInboundOptions:
		return validateTrojanInbound(path, value)
	case TrojanInboundOptions:
		return validateTrojanInbound(path, &value)
	case *AnyTLSInboundOptions:
		return validateAnyTLSInbound(path, value)
	case AnyTLSInboundOptions:
		return validateAnyTLSInbound(path, &value)
	case *TUICInboundOptions:
		return validateTUICInbound(path, value)
	case TUICInboundOptions:
		return validateTUICInbound(path, &value)
	case *HysteriaInboundOptions:
		return validateHysteriaInbound(path, value)
	case HysteriaInboundOptions:
		return validateHysteriaInbound(path, &value)
	case *Hysteria2InboundOptions:
		return validateHysteria2Inbound(path, value)
	case Hysteria2InboundOptions:
		return validateHysteria2Inbound(path, &value)
	case *ShadowsocksInboundOptions:
		return validateShadowsocksInbound(path, value)
	case ShadowsocksInboundOptions:
		return validateShadowsocksInbound(path, &value)
	case *ShadowTLSInboundOptions:
		return validateShadowTLSInbound(path, value)
	case ShadowTLSInboundOptions:
		return validateShadowTLSInbound(path, &value)
	case *NaiveInboundOptions:
		return validateNaiveInbound(path, value)
	case NaiveInboundOptions:
		return validateNaiveInbound(path, &value)
	}
	return nil
}

func validateOutboundOptions(path, protocol string, options any) error {
	switch value := options.(type) {
	case *VLESSOutboundOptions:
		return validateVLESSOutbound(path, value)
	case VLESSOutboundOptions:
		return validateVLESSOutbound(path, &value)
	case *VMessOutboundOptions:
		return validateVMessOutbound(path, value)
	case VMessOutboundOptions:
		return validateVMessOutbound(path, &value)
	case *TrojanOutboundOptions:
		return validateTrojanOutbound(path, value)
	case TrojanOutboundOptions:
		return validateTrojanOutbound(path, &value)
	case *AnyTLSOutboundOptions:
		return validateAnyTLSOutbound(path, value)
	case AnyTLSOutboundOptions:
		return validateAnyTLSOutbound(path, &value)
	case *TUICOutboundOptions:
		return validateTUICOutbound(path, value)
	case TUICOutboundOptions:
		return validateTUICOutbound(path, &value)
	case *HysteriaOutboundOptions:
		return validateHysteriaOutbound(path, value)
	case HysteriaOutboundOptions:
		return validateHysteriaOutbound(path, &value)
	case *Hysteria2OutboundOptions:
		return validateHysteria2Outbound(path, value)
	case Hysteria2OutboundOptions:
		return validateHysteria2Outbound(path, &value)
	case *ShadowsocksOutboundOptions:
		return validateShadowsocksOutbound(path, value)
	case ShadowsocksOutboundOptions:
		return validateShadowsocksOutbound(path, &value)
	case *ShadowTLSOutboundOptions:
		return validateShadowTLSOutbound(path, value)
	case ShadowTLSOutboundOptions:
		return validateShadowTLSOutbound(path, &value)
	case *NaiveOutboundOptions:
		return validateNaiveOutbound(path, value)
	case NaiveOutboundOptions:
		return validateNaiveOutbound(path, &value)
	case *SSHOutboundOptions:
		return validateSSHOutbound(path, value)
	case SSHOutboundOptions:
		return validateSSHOutbound(path, &value)
	}
	return nil
}

func validationError(path, field, reason, expected string) error {
	return E.New("configuration invalid: protocol field ", path+"."+field, ": ", reason, ". Expected: ", expected)
}

func requireUsers(path string, users int) error {
	if users == 0 {
		return validationError(path, "users", "no users were configured", "at least one user")
	}
	return nil
}

func validateUUID(path, field, value string) error {
	if _, err := uuid.FromString(value); err != nil {
		return validationError(path, field, "UUID format is invalid", "a valid UUID")
	}
	return nil
}

func validateNonEmpty(path, field, value string) error {
	if strings.TrimSpace(value) == "" {
		return validationError(path, field, "value is empty", "a non-empty value")
	}
	return nil
}

func validateUnique(path, field string, values []string) error {
	seen := make(map[string]struct{}, len(values))
	for i, value := range values {
		if _, ok := seen[value]; ok {
			return validationError(path, fmt.Sprintf("%s[%d]", field, i), "duplicate identifier", "unique identifiers")
		}
		seen[value] = struct{}{}
	}
	return nil
}

func validateInboundTLS(path string, tls *InboundTLSOptions, required bool) error {
	if tls == nil {
		if required {
			return validationError(path, "tls", "TLS is required", "tls.enabled=true")
		}
		return nil
	}
	if !tls.Enabled {
		if !reflect.ValueOf(*tls).IsZero() {
			return validationError(path, "tls.enabled", "TLS fields are configured while TLS is disabled", "remove TLS fields or set enabled=true")
		}
		if required {
			return validationError(path, "tls.enabled", "TLS is required", "true")
		}
	}
	if tls.Enabled && tls.Reality != nil && tls.Reality.Enabled {
		if err := validateNonEmpty(path, "tls.reality.private_key", tls.Reality.PrivateKey); err != nil {
			return err
		}
		if err := validateNonEmpty(path, "tls.reality.handshake.server", tls.Reality.Handshake.Server); err != nil {
			return err
		}
		if tls.Reality.Handshake.ServerPort == 0 {
			return validationError(path, "tls.reality.handshake.server_port", "port is zero", "a fixed port from 1 to 65535")
		}
	}
	return nil
}

func validateOutboundTLS(path string, tls *OutboundTLSOptions, required bool) error {
	if tls == nil {
		if required {
			return validationError(path, "tls", "TLS is required", "tls.enabled=true")
		}
		return nil
	}
	if !tls.Enabled {
		if !reflect.ValueOf(*tls).IsZero() {
			return validationError(path, "tls.enabled", "TLS fields are configured while TLS is disabled", "remove TLS fields or set enabled=true")
		}
		if required {
			return validationError(path, "tls.enabled", "TLS is required", "true")
		}
	}
	if tls.Enabled && tls.Reality != nil && tls.Reality.Enabled {
		if err := validateNonEmpty(path, "tls.reality.public_key", tls.Reality.PublicKey); err != nil {
			return err
		}
	}
	return nil
}

func validateV2RayTransport(path string, transport *V2RayTransportOptions, tlsEnabled bool) error {
	if transport == nil || transport.Type == "" {
		return nil
	}
	if transport.Type == C.V2RayTransportTypeQUIC && !tlsEnabled {
		return validationError(path, "transport", "QUIC transport requires TLS", "tls.enabled=true")
	}
	if transport.Type == C.V2RayTransportTypeGRPC && strings.TrimSpace(transport.GRPCOptions.ServiceName) == "" {
		return validationError(path, "transport.service_name", "gRPC service name is missing", "a non-empty service name")
	}
	return nil
}

func validateVLESSInbound(path string, options *VLESSInboundOptions) error {
	if err := requireUsers(path, len(options.Users)); err != nil {
		return err
	}
	ids := make([]string, len(options.Users))
	for i, user := range options.Users {
		if err := validateUUID(path, fmt.Sprintf("users[%d].uuid", i), user.UUID); err != nil {
			return err
		}
		ids[i] = user.UUID
	}
	if err := validateUnique(path, "users", ids); err != nil {
		return err
	}
	if err := validateInboundTLS(path, options.TLS, false); err != nil {
		return err
	}
	return validateV2RayTransport(path, options.Transport, options.TLS != nil && options.TLS.Enabled)
}

func validateVLESSOutbound(path string, options *VLESSOutboundOptions) error {
	if err := validateUUID(path, "uuid", options.UUID); err != nil {
		return err
	}
	if err := validateOutboundTLS(path, options.TLS, false); err != nil {
		return err
	}
	return validateV2RayTransport(path, options.Transport, options.TLS != nil && options.TLS.Enabled)
}

func validateVMessInbound(path string, options *VMessInboundOptions) error {
	if err := requireUsers(path, len(options.Users)); err != nil {
		return err
	}
	ids := make([]string, len(options.Users))
	for i, user := range options.Users {
		if err := validateUUID(path, fmt.Sprintf("users[%d].uuid", i), user.UUID); err != nil {
			return err
		}
		if user.AlterId < 0 {
			return validationError(path, fmt.Sprintf("users[%d].alterId", i), "negative value", "a non-negative number")
		}
		ids[i] = user.UUID
	}
	if err := validateUnique(path, "users", ids); err != nil {
		return err
	}
	if err := validateInboundTLS(path, options.TLS, false); err != nil {
		return err
	}
	return validateV2RayTransport(path, options.Transport, options.TLS != nil && options.TLS.Enabled)
}

func validateVMessOutbound(path string, options *VMessOutboundOptions) error {
	if err := validateUUID(path, "uuid", options.UUID); err != nil {
		return err
	}
	if options.AlterId < 0 {
		return validationError(path, "alter_id", "negative value", "a non-negative number")
	}
	if err := validateOutboundTLS(path, options.TLS, false); err != nil {
		return err
	}
	return validateV2RayTransport(path, options.Transport, options.TLS != nil && options.TLS.Enabled)
}

func validateTrojanInbound(path string, options *TrojanInboundOptions) error {
	if err := requireUsers(path, len(options.Users)); err != nil {
		return err
	}
	passwords := make([]string, len(options.Users))
	for i, user := range options.Users {
		if err := validateNonEmpty(path, fmt.Sprintf("users[%d].password", i), user.Password); err != nil {
			return err
		}
		passwords[i] = user.Password
	}
	if err := validateUnique(path, "users", passwords); err != nil {
		return err
	}
	if err := validateInboundTLS(path, options.TLS, true); err != nil {
		return err
	}
	return validateV2RayTransport(path, options.Transport, options.TLS != nil && options.TLS.Enabled)
}

func validateTrojanOutbound(path string, options *TrojanOutboundOptions) error {
	if err := validateNonEmpty(path, "password", options.Password); err != nil {
		return err
	}
	if err := validateOutboundTLS(path, options.TLS, true); err != nil {
		return err
	}
	return validateV2RayTransport(path, options.Transport, options.TLS != nil && options.TLS.Enabled)
}

func validateSSHOutbound(path string, options *SSHOutboundOptions) error {
	if err := validateNonEmpty(path, "server", options.Server); err != nil {
		return err
	}
	if err := validateNonEmpty(path, "user", options.User); err != nil {
		return err
	}
	if options.ServerPort == 0 {
		return validationError(path, "server_port", "port is zero", "a fixed port from 1 to 65535")
	}
	if options.Password == "" && len(options.PrivateKey) == 0 && options.PrivateKeyPath == "" {
		return validationError(path, "authentication", "no authentication method configured", "password or private_key")
	}
	if len(options.HostKey) == 0 {
		return validationError(path, "host_key", "host key pinning is required", "at least one authorized SSH host key")
	}
	return nil
}

func validateAnyTLSInbound(path string, options *AnyTLSInboundOptions) error {
	if err := requireUsers(path, len(options.Users)); err != nil {
		return err
	}
	passwords := make([]string, len(options.Users))
	for i, user := range options.Users {
		if err := validateNonEmpty(path, fmt.Sprintf("users[%d].password", i), user.Password); err != nil {
			return err
		}
		passwords[i] = user.Password
	}
	if err := validateUnique(path, "users", passwords); err != nil {
		return err
	}
	return validateInboundTLS(path, options.TLS, true)
}

func validateAnyTLSOutbound(path string, options *AnyTLSOutboundOptions) error {
	if err := validateNonEmpty(path, "password", options.Password); err != nil {
		return err
	}
	return validateOutboundTLS(path, options.TLS, true)
}

func validateTUICInbound(path string, options *TUICInboundOptions) error {
	if err := requireUsers(path, len(options.Users)); err != nil {
		return err
	}
	ids := make([]string, len(options.Users))
	for i, user := range options.Users {
		if err := validateUUID(path, fmt.Sprintf("users[%d].uuid", i), user.UUID); err != nil {
			return err
		}
		if err := validateNonEmpty(path, fmt.Sprintf("users[%d].password", i), user.Password); err != nil {
			return err
		}
		ids[i] = user.UUID
	}
	if err := validateUnique(path, "users", ids); err != nil {
		return err
	}
	return validateInboundTLS(path, options.TLS, true)
}

func validateTUICOutbound(path string, options *TUICOutboundOptions) error {
	if err := validateUUID(path, "uuid", options.UUID); err != nil {
		return err
	}
	if err := validateNonEmpty(path, "password", options.Password); err != nil {
		return err
	}
	if options.UDPOverStream && options.UDPRelayMode == "quic" {
		return validationError(path, "udp_over_stream", "incompatible with udp_relay_mode=quic", "disable udp_over_stream or use udp_relay_mode=native")
	}
	return validateOutboundTLS(path, options.TLS, true)
}

func validateHysteriaInbound(path string, options *HysteriaInboundOptions) error {
	if options.UpMbps < 0 || options.DownMbps < 0 {
		return validationError(path, "up_mbps/down_mbps", "negative bandwidth", "non-negative values")
	}
	return validateInboundTLS(path, options.TLS, true)
}

func validateHysteriaOutbound(path string, options *HysteriaOutboundOptions) error {
	if options.UpMbps < 0 || options.DownMbps < 0 {
		return validationError(path, "up_mbps/down_mbps", "negative bandwidth", "non-negative values")
	}
	return validateOutboundTLS(path, options.TLS, true)
}

func validateHysteria2Inbound(path string, options *Hysteria2InboundOptions) error {
	if options.UpMbps < 0 || options.DownMbps < 0 {
		return validationError(path, "up_mbps/down_mbps", "negative bandwidth", "non-negative values")
	}
	if err := validateInboundTLS(path, options.TLS, true); err != nil {
		return err
	}
	if options.Obfs != nil && strings.TrimSpace(options.Obfs.Password) == "" {
		return validationError(path, "obfs.password", "value is empty", "a non-empty password")
	}
	return nil
}

func validateHysteria2Outbound(path string, options *Hysteria2OutboundOptions) error {
	if options.UpMbps < 0 || options.DownMbps < 0 {
		return validationError(path, "up_mbps/down_mbps", "negative bandwidth", "non-negative values")
	}
	return validateOutboundTLS(path, options.TLS, true)
}

func validateShadowsocksInbound(path string, options *ShadowsocksInboundOptions) error {
	if options.Managed && (len(options.Users) > 0 || len(options.Destinations) > 0) {
		return validationError(path, "managed", "managed mode cannot be combined with users or destinations", "remove users/destinations or disable managed")
	}
	if len(options.Users) > 0 && len(options.Destinations) > 0 {
		return validationError(path, "users/destinations", "users and destinations are mutually exclusive", "configure only one mode")
	}
	if options.Method != "none" && len(options.Users) == 0 && len(options.Destinations) == 0 {
		if err := validateNonEmpty(path, "password", options.Password); err != nil {
			return err
		}
	}
	for i, user := range options.Users {
		if err := validateNonEmpty(path, fmt.Sprintf("users[%d].password", i), user.Password); err != nil {
			return err
		}
	}
	for i, destination := range options.Destinations {
		if err := validateNonEmpty(path, fmt.Sprintf("destinations[%d].password", i), destination.Password); err != nil {
			return err
		}
	}
	return nil
}

func validateShadowsocksOutbound(path string, options *ShadowsocksOutboundOptions) error {
	if options.Method == "none" {
		return nil
	}
	return validateNonEmpty(path, "password", options.Password)
}

func validateShadowTLSHandshake(path, field string, handshake ShadowTLSHandshakeOptions, optional bool) error {
	if handshake.Server == "" {
		if optional {
			return nil
		}
		return validationError(path, field+".server", "handshake server is missing", "a server address")
	}
	if handshake.ServerPort == 0 {
		return validationError(path, field+".server_port", "handshake port is zero", "a fixed port from 1 to 65535")
	}
	return nil
}

func validateShadowTLSInbound(path string, options *ShadowTLSInboundOptions) error {
	version := options.Version
	if version == 0 {
		version = 1
	}
	if version < 1 || version > 3 {
		return validationError(path, "version", "unsupported ShadowTLS version", "1, 2 or 3")
	}
	if version == 1 && (options.Password != "" || len(options.Users) > 0) {
		return validationError(path, "password/users", "these fields are not supported by ShadowTLS v1", "remove password and users")
	}
	if version == 2 {
		if err := validateNonEmpty(path, "password", options.Password); err != nil {
			return err
		}
		if len(options.Users) > 0 || options.StrictMode || options.WildcardSNI != ShadowTLSWildcardSNIOff {
			return validationError(path, "strict_mode/wildcard_sni/users", "field is only supported by ShadowTLS v3", "remove the v3-only fields")
		}
	}
	if version == 3 {
		if options.Password != "" {
			return validationError(path, "password", "password is unavailable in ShadowTLS v3 inbound", "use users[].password")
		}
		if err := requireUsers(path, len(options.Users)); err != nil {
			return err
		}
		passwords := make([]string, len(options.Users))
		for i, user := range options.Users {
			if err := validateNonEmpty(path, fmt.Sprintf("users[%d].password", i), user.Password); err != nil {
				return err
			}
			passwords[i] = user.Password
		}
		if err := validateUnique(path, "users", passwords); err != nil {
			return err
		}
	}
	if version == 1 && options.HandshakeForServerName != nil {
		return validationError(path, "handshake_for_server_name", "field is unavailable in ShadowTLS v1", "remove the field")
	}
	if version == 1 && options.StrictMode {
		return validationError(path, "strict_mode", "field is unavailable in ShadowTLS v1", "false")
	}
	if err := validateShadowTLSHandshake(path, "handshake", options.Handshake, options.WildcardSNI == ShadowTLSWildcardSNIAll); err != nil {
		return err
	}
	return nil
}

func validateShadowTLSOutbound(path string, options *ShadowTLSOutboundOptions) error {
	version := options.Version
	if version == 0 {
		version = 1
	}
	if version < 1 || version > 3 {
		return validationError(path, "version", "unsupported ShadowTLS version", "1, 2 or 3")
	}
	if version == 1 && options.Password != "" {
		return validationError(path, "password", "password is unavailable in ShadowTLS v1", "remove the field")
	}
	if version > 1 {
		if err := validateNonEmpty(path, "password", options.Password); err != nil {
			return err
		}
	}
	return validateOutboundTLS(path, options.TLS, true)
}

func validateNaiveInbound(path string, options *NaiveInboundOptions) error {
	if err := requireUsers(path, len(options.Users)); err != nil {
		return err
	}
	requiresTLS := options.Network == "" || strings.Contains(string(options.Network), "udp")
	return validateInboundTLS(path, options.TLS, requiresTLS)
}

func validateNaiveOutbound(path string, options *NaiveOutboundOptions) error {
	if err := validateNonEmpty(path, "username", options.Username); err != nil {
		return err
	}
	if err := validateNonEmpty(path, "password", options.Password); err != nil {
		return err
	}
	return validateOutboundTLS(path, options.TLS, true)
}
