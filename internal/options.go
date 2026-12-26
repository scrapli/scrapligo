package internal

import (
	"unsafe"

	scrapligologging "github.com/scrapli/scrapligo/v2/logging"
)

// TransportKind is an enum(ish) representing the kind of transport a Cli should use.
type TransportKind uint8

// enumerations of TransportKind.
const (
	TransportKindBin TransportKind = iota
	TransportKindTelnet
	TransportKindSSH2
	TransportKindTest
)

var zero uint64 //nolint: gochecknoglobals

// Options holds options for all driver kinds (cli and netconf).
type Options struct {
	Cli     CliOptions
	Netconf NetconfOptions

	Logger      any
	LoggerLevel scrapligologging.LogLevel

	Port uint16

	TransportKind TransportKind

	Session   SessionOptions
	Auth      AuthOptions
	Transport TransportOptions
}

// NewOptions returns a new options object.
func NewOptions() *Options {
	return &Options{
		Logger:        nil,
		LoggerLevel:   scrapligologging.Warn,
		TransportKind: TransportKindBin,
		Port:          0,
		Cli: CliOptions{
			DefinitionFileOrName: "default",
		},
		Netconf: NetconfOptions{},
		Session: SessionOptions{
			NormalizeLineFeeds:          true,
			NormalizeTrailingWhitespace: true,
		},
		Auth: AuthOptions{
			LookupMap: make(map[string]string),
		},
	}
}

// GetLogger returns the AnyLogger wrapped around the configured logger options.
func (o *Options) GetLogger() *scrapligologging.AnyLogger {
	return scrapligologging.LoggerToAnyLogger(o.Logger, o.LoggerLevel)
}

// Apply applies the Options to the given driver options struct at optionsPtr.
func (o *Options) Apply(userData, optionsPtr uintptr) error {
	opts := (*driverOptions)(unsafe.Pointer(optionsPtr)) //nolint: govet

	ld := GetLoggerDispatcher()

	err := ld.Register(userData, o.Logger, o.LoggerLevel)
	if err != nil {
		return err
	}

	opts.userData = userData
	opts.loggerLevel = uint8(scrapligologging.IntFromLevel(o.LoggerLevel))
	opts.loggerCallback = ld.GetLoggerCallback()

	opts.port = &o.Port

	o.Cli.apply(opts)
	o.Netconf.apply(opts.userData, opts)
	o.Session.apply(opts.userData, opts)
	o.Auth.apply(opts)

	opts.transportKind = uint8(o.TransportKind)

	switch o.TransportKind {
	case TransportKindBin:
		o.Transport.Bin.apply(opts)
	case TransportKindSSH2:
		o.Transport.SSH2.apply(opts)
	case TransportKindTelnet:
	case TransportKindTest:
		o.Transport.Test.apply(opts)
	}

	return nil
}

// CliOptions holds cli specific options.
type CliOptions struct {
	DefinitionFileOrName string

	DefinitionPlatform string
	DefinitionString   string

	SkipStaticOptions bool

	NormalizeLineFeeds          bool
	NormalizeTrailingWhitespace bool
}

func (o *CliOptions) apply(opts *driverOptions) {
	if o.DefinitionString == "" {
		return
	}

	opts.cli.definitionStr = uintptr(unsafe.Pointer(unsafe.StringData(o.DefinitionString)))
	opts.cli.definitionStrLen = uintptr(len(o.DefinitionString))
}

// NetconfOptions holds netconf specific options.
type NetconfOptions struct {
	ErrorTag              string
	PreferredVersion      string
	MessagePollIntervalNS uint64
	CapabilitiesCallback  func(serverCapabilities string) string
}

func (o *NetconfOptions) apply(userData uintptr, opts *driverOptions) {
	if o.ErrorTag != "" {
		opts.netconf.errorTag = uintptr(unsafe.Pointer(unsafe.StringData(o.ErrorTag)))
		opts.netconf.errorTagLen = uintptr(len(o.ErrorTag))
	}

	if o.PreferredVersion != "" {
		opts.netconf.preferredVersion = uintptr(
			unsafe.Pointer(unsafe.StringData(o.PreferredVersion)),
		)
		opts.netconf.preferredVersionLen = uintptr(len(o.PreferredVersion))
	}

	if o.MessagePollIntervalNS != 0 {
		opts.netconf.messagePollInterval = &o.MessagePollIntervalNS
	}

	if o.CapabilitiesCallback != nil {
		cd := GetNetconfCapabiltiesDispatcher()

		cd.Register(userData, o.CapabilitiesCallback)

		opts.netconf.capabilitiesCallback = cd.GetCapabilitiesCallback()
	}
}

// SessionOptions holds options specific to the zig "Session" that lives in a driver.
type SessionOptions struct {
	ReadSize     *uint64
	ReadMinDelay *uint64
	ReadMaxDelay *uint64
	ReturnChar   string

	OperationTimeoutNs      *uint64
	OperationMaxSearchDepth *uint64

	ScratchInitialSize *uint64
	ScratchRetainMax   *uint64

	NormalizeLineFeeds          bool
	NormalizeTrailingWhitespace bool

	RecorderPath     string
	RecorderCallback func(buf string)
}

func (o *SessionOptions) apply(userData uintptr, opts *driverOptions) {
	if o.ReadSize != nil {
		opts.session.readSize = o.ReadSize
	}

	if o.ReadMinDelay != nil {
		opts.session.readMinDelayNs = o.ReadMinDelay
	}

	if o.ReadMaxDelay != nil {
		opts.session.readMaxDelayNs = o.ReadMaxDelay
	}

	if o.ReturnChar != "" {
		opts.session.returnChar = uintptr(unsafe.Pointer(unsafe.StringData(o.ReturnChar)))
		opts.session.returnCharLen = uintptr(len(o.ReturnChar))
	}

	if o.OperationTimeoutNs != nil {
		opts.session.operationTimeoutNs = o.OperationTimeoutNs
	} else {
		// if user does not provide a timeout we assume they want to govern all timeouts via context
		// cancellation
		opts.session.operationTimeoutNs = &zero
	}

	if o.OperationMaxSearchDepth != nil {
		opts.session.operationMaxSearchDepth = o.OperationMaxSearchDepth
	}

	if o.ScratchInitialSize != nil {
		opts.session.scratchInitialSize = o.ScratchInitialSize
	}

	if o.ScratchRetainMax != nil {
		opts.session.scratchRetainMax = o.ScratchRetainMax
	}

	if !o.NormalizeLineFeeds {
		opts.session.normalizeLineFeeds = &o.NormalizeLineFeeds
	}

	if !o.NormalizeTrailingWhitespace {
		opts.session.normalizeTrailingWhitespace = &o.NormalizeTrailingWhitespace
	}

	if o.RecorderPath != "" {
		opts.session.recordDestination = uintptr(unsafe.Pointer(unsafe.StringData(o.RecorderPath)))
		opts.session.recordDestinationLen = uintptr(len(o.RecorderPath))
	} else if o.RecorderCallback != nil {
		rd := GetRecorderDispatcher()

		rd.Register(userData, o.RecorderCallback)

		opts.session.recorderCallback = rd.GetRecorderCallback()
	}
}

// AuthOptions holds auth related options for driveres.
type AuthOptions struct {
	Username string
	Password string

	PrivateKeyPath       string
	PrivateKeyPassphrase string
	PrivateKeyContent    string
	CertificatePath      string
	CertificateContent   string

	LookupMap        map[string]string
	lookupMapKeys    []string
	lookupMapKeyLens []uint16
	lookupMapVals    []string
	lookupMapValLens []uint16

	ForceInSessionAuth  bool
	BypassInSessionAuth bool

	UsernamePattern   string
	PasswordPattern   string
	PassphrasePattern string
}

// applyCertificate sets the OpenSSH user certificate options, if any.
func (o *AuthOptions) applyCertificate(opts *driverOptions) {
	if o.CertificatePath != "" {
		opts.auth.certificatePath = uintptr(unsafe.Pointer(unsafe.StringData(o.CertificatePath)))
		opts.auth.certificatePathLen = uintptr(len(o.CertificatePath))
	}

	if o.CertificateContent != "" {
		opts.auth.certificateContent = uintptr(
			unsafe.Pointer(unsafe.StringData(o.CertificateContent)),
		)
		opts.auth.certificateContentLen = uintptr(len(o.CertificateContent))
	}
}

func (o *AuthOptions) apply(opts *driverOptions) {
	if o.Username != "" {
		opts.auth.username = uintptr(unsafe.Pointer(unsafe.StringData(o.Username)))
		opts.auth.usernameLen = uintptr(len(o.Username))
	}

	if o.Password != "" {
		opts.auth.password = uintptr(unsafe.Pointer(unsafe.StringData(o.Password)))
		opts.auth.passwordLen = uintptr(len(o.Password))
	}

	if o.PrivateKeyPath != "" {
		opts.auth.privateKeyPath = uintptr(unsafe.Pointer(unsafe.StringData(o.PrivateKeyPath)))
		opts.auth.privateKeyPathLen = uintptr(len(o.PrivateKeyPath))
	}

	if o.PrivateKeyPassphrase != "" {
		opts.auth.privateKeyPassphrase = uintptr(
			unsafe.Pointer(unsafe.StringData(o.PrivateKeyPassphrase)),
		)
		opts.auth.privateKeyPassphraseLen = uintptr(len(o.PrivateKeyPassphrase))
	}

	if o.PrivateKeyContent != "" {
		opts.auth.privateKeyContent = uintptr(
			unsafe.Pointer(unsafe.StringData(o.PrivateKeyContent)),
		)
		opts.auth.privateKeyContentLen = uintptr(len(o.PrivateKeyContent))
	}

	o.applyCertificate(opts)

	if len(o.LookupMap) > 0 {
		// this ensures that the string/uint16 slices have a lifetime that lasts as long as
		// `o` which we know will last as long as the option apply process in zig
		o.lookupMapKeys = make([]string, len(o.LookupMap))
		o.lookupMapKeyLens = make([]uint16, len(o.LookupMap))
		o.lookupMapVals = make([]string, len(o.LookupMap))
		o.lookupMapValLens = make([]uint16, len(o.LookupMap))

		var count uint16

		for k, v := range o.LookupMap {
			o.lookupMapKeys[count] = k
			o.lookupMapKeyLens[count] = uint16(len(k)) //nolint: gosec

			o.lookupMapVals[count] = v
			o.lookupMapValLens[count] = uint16(len(v)) //nolint: gosec

			count++
		}

		opts.auth.lookups.keys = uintptr(unsafe.Pointer(&o.lookupMapKeys[0]))
		opts.auth.lookups.keysLens = uintptr(unsafe.Pointer(&o.lookupMapKeyLens[0]))

		opts.auth.lookups.vals = uintptr(unsafe.Pointer(&o.lookupMapVals[0]))
		opts.auth.lookups.valsLens = uintptr(unsafe.Pointer(&o.lookupMapValLens[0]))

		opts.auth.lookups.count = count
	}

	if o.ForceInSessionAuth {
		opts.auth.forceInSessionAuth = &o.ForceInSessionAuth
	}

	if o.BypassInSessionAuth {
		opts.auth.bypassInSessionAuth = &o.BypassInSessionAuth
	}

	if o.UsernamePattern != "" {
		opts.auth.usernamePattern = uintptr(unsafe.Pointer(unsafe.StringData(o.UsernamePattern)))
		opts.auth.usernamePatternLen = uintptr(len(o.UsernamePattern))
	}

	if o.PasswordPattern != "" {
		opts.auth.passwordPattern = uintptr(unsafe.Pointer(unsafe.StringData(o.PasswordPattern)))
		opts.auth.passwordPatternLen = uintptr(len(o.PasswordPattern))
	}

	if o.PassphrasePattern != "" {
		opts.auth.privateKeyPassphrasePattern = uintptr(
			unsafe.Pointer(unsafe.StringData(o.PassphrasePattern)),
		)
		opts.auth.privateKeyPassphrasePatternLen = uintptr(len(o.PassphrasePattern))
	}
}

// TransportOptions holds transport specific options.
type TransportOptions struct {
	Bin  TransportBinOptions
	SSH2 TransportSSH2Options
	Test TransportTestOptions
}

// TransportBinOptions holds "bin" transport specific options.
type TransportBinOptions struct {
	Bin              string
	ExtraOpenArgs    string
	OverrideOpenArgs string
	SSHConfigPath    string
	KnownHostsPath   string
	EnableStrictKey  bool
	TermHeight       *uint16
	TermWidth        *uint16
}

func (o *TransportBinOptions) apply(opts *driverOptions) {
	if o.Bin != "" {
		opts.transport.bin.bin = uintptr(unsafe.Pointer(unsafe.StringData(o.Bin)))
		opts.transport.bin.binLen = uintptr(len(o.Bin))
	}

	if o.ExtraOpenArgs != "" {
		opts.transport.bin.extraOpenArgs = uintptr(
			unsafe.Pointer(unsafe.StringData(o.ExtraOpenArgs)),
		)
		opts.transport.bin.extraOpenArgsLen = uintptr(len(o.ExtraOpenArgs))
	}

	if o.OverrideOpenArgs != "" {
		opts.transport.bin.overrideOpenArgs = uintptr(
			unsafe.Pointer(unsafe.StringData(o.OverrideOpenArgs)),
		)
		opts.transport.bin.overrideOpenArgsLen = uintptr(len(o.OverrideOpenArgs))
	}

	if o.SSHConfigPath != "" {
		opts.transport.bin.sshConfigPath = uintptr(
			unsafe.Pointer(unsafe.StringData(o.SSHConfigPath)),
		)
		opts.transport.bin.sshConfigPathLen = uintptr(len(o.SSHConfigPath))
	}

	if o.KnownHostsPath != "" {
		opts.transport.bin.knownHostsPath = uintptr(
			unsafe.Pointer(unsafe.StringData(o.KnownHostsPath)),
		)
		opts.transport.bin.knownHostsPathLen = uintptr(len(o.KnownHostsPath))
	}

	if o.EnableStrictKey {
		opts.transport.bin.enableStrictKey = &o.EnableStrictKey
	}

	if o.TermHeight != nil {
		opts.transport.bin.termHeight = o.TermHeight
	}

	if o.TermWidth != nil {
		opts.transport.bin.termWidth = o.TermWidth
	}
}

// TransportSSH2Options holds (lib)"ssh2" transport specific options.
type TransportSSH2Options struct {
	KnownHostsPath     string
	LibSSH2Trace       bool
	KeepaliveIntervalS uint32

	// proxy jump related
	ProxyJumpHost                 string
	ProxyJumpPort                 uint16
	ProxyJumpUsername             string
	ProxyJumpPassword             string
	ProxyJumpPrivateKeyPath       string
	ProxyJumpPrivateKeyPassphrase string
	ProxyJumpLibSSH2Trace         bool
}

func (o *TransportSSH2Options) apply(opts *driverOptions) {
	if o.KnownHostsPath != "" {
		opts.transport.ssh2.knownHostsPath = uintptr(
			unsafe.Pointer(unsafe.StringData(o.KnownHostsPath)),
		)
		opts.transport.ssh2.knownHostsPathLen = uintptr(len(o.KnownHostsPath))
	}

	if o.LibSSH2Trace {
		opts.transport.ssh2.libssh2Trace = &o.LibSSH2Trace
	}

	if o.KeepaliveIntervalS != 0 {
		opts.transport.ssh2.keepaliveIntervalS = &o.KeepaliveIntervalS
	}

	if o.ProxyJumpHost != "" {
		opts.transport.ssh2.proxyJumpHost = uintptr(
			unsafe.Pointer(unsafe.StringData(o.ProxyJumpHost)),
		)
		opts.transport.ssh2.proxyJumpHostLen = uintptr(len(o.ProxyJumpHost))
	}

	if o.ProxyJumpPort != 0 {
		opts.transport.ssh2.proxyJumpPort = &o.ProxyJumpPort
	}

	if o.ProxyJumpUsername != "" {
		opts.transport.ssh2.proxyJumpUsername = uintptr(
			unsafe.Pointer(unsafe.StringData(o.ProxyJumpUsername)),
		)
		opts.transport.ssh2.proxyJumpUsernameLen = uintptr(len(o.ProxyJumpUsername))
	}

	if o.ProxyJumpPassword != "" {
		opts.transport.ssh2.proxyJumpPassword = uintptr(
			unsafe.Pointer(unsafe.StringData(o.ProxyJumpPassword)),
		)
		opts.transport.ssh2.proxyJumpPasswordLen = uintptr(len(o.ProxyJumpPassword))
	}

	if o.ProxyJumpPrivateKeyPath != "" {
		opts.transport.ssh2.proxyJumpPrivateKeyPath = uintptr(
			unsafe.Pointer(unsafe.StringData(o.ProxyJumpPrivateKeyPath)),
		)
		opts.transport.ssh2.proxyJumpPrivateKeyPathLen = uintptr(len(o.ProxyJumpPrivateKeyPath))
	}

	if o.ProxyJumpPrivateKeyPassphrase != "" {
		opts.transport.ssh2.proxyJumpPrivateKeyPassphrase = uintptr(
			unsafe.Pointer(unsafe.StringData(o.ProxyJumpPrivateKeyPassphrase)),
		)
		opts.transport.ssh2.proxyJumpPrivateKeyPassphraseLen = uintptr(
			len(o.ProxyJumpPrivateKeyPassphrase),
		)
	}

	if o.ProxyJumpLibSSH2Trace {
		opts.transport.ssh2.proxyJumpLibssh2Trace = &o.ProxyJumpLibSSH2Trace
	}
}

// TransportTestOptions holds test/file transport specific options.
type TransportTestOptions struct {
	F string
}

func (o *TransportTestOptions) apply(opts *driverOptions) {
	if o.F != "" {
		opts.transport.test.f = uintptr(unsafe.Pointer(unsafe.StringData(o.F)))
		opts.transport.test.fLen = uintptr(len(o.F))
	}
}
