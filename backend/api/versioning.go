package api

var Version = "dev"
var CommitHash = "dev"
var GoVersion = "dev"
var NodeVersion = "dev"

// BuildDate is the UTC instant (RFC 3339) the binary was built, injected by the
// release pipeline through -ldflags; empty in development builds.
var BuildDate = ""
