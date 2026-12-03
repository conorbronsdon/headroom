package credstore

import "errors"

// ReadOnlyCredentials is the conorbronsdon/headroom readonly-credentials build
// switch. While it is true, no provider ever refreshes a sign-in: Refresh and
// RefreshTokens refuse before taking any lock, contacting the network or
// writing a file. Headroom then reads whatever token the provider's own CLI
// last saved and reports the provider as needing that CLI when the token is
// expired. It exists because many concurrent Claude Code / Codex sessions share
// these files, and a refresh race spends the refresh token and signs them out.
var ReadOnlyCredentials = true

// ReasonReadOnlyBuild marks a refusal by the read-only build.
const ReasonReadOnlyBuild NotWritableReason = "read-only build"

var errReadOnlyBuild = errors.New("this Headroom build never refreshes or writes sign-ins; open the provider's own CLI (Claude Code, Codex, Grok) to refresh")

// ReadOnlyRefusal is the error every refresh path returns in the read-only build.
// errors.Is(err, ErrNotWritable) holds, so providers take their existing
// "store not writable" path, which re-reads the file and never exchanges.
func ReadOnlyRefusal(path string) error {
	return &NotWritableError{Path: path, Reason: ReasonReadOnlyBuild, Err: errReadOnlyBuild}
}
