//go:build linux

package sandbox

// The Landlock kernel interface, from <linux/landlock.h>.
const (
	// The Landlock syscalls have the same numbers on every architecture.
	sysLandlockCreateRuleset = 444
	sysLandlockAddRule       = 445
	sysLandlockRestrictSelf  = 446

	landlockCreateRulesetVersion = 1 << 0
	landlockRulePathBeneath      = 1

	landlockAccessFSExecute     = 1 << 0
	landlockAccessFSWriteFile   = 1 << 1
	landlockAccessFSReadFile    = 1 << 2
	landlockAccessFSReadDir     = 1 << 3
	landlockAccessFSResolveUnix = 1 << 16
	landlockAccessNetBindTCP    = 1 << 0
	landlockAccessNetConnectTCP = 1 << 1
	landlockScopeAbstractUnix   = 1 << 0
	landlockScopeSignal         = 1 << 1

	prSetNoNewPrivs = 38
	oPath           = 0x200000 // O_PATH, the same on every architecture Go builds for on Linux
)

// struct landlock_ruleset_attr, 48 bytes.
type rulesetAttr struct {
	handledAccessFS  uint64
	handledAccessNet uint64
	scoped           uint64
	quietAccessFS    uint64
	quietAccessNet   uint64
	quietScoped      uint64
}
