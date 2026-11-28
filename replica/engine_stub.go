//go:build !cgo && !((darwin || linux) && (amd64 || arm64))

package replica

// Supported reports whether this build can open a replica. The replica
// engine is libSQL's C library, which a build without cgo loads as a shared
// library only on the targets go-libsql embeds one for (darwin and linux, on
// amd64 and arm64), so a build without cgo for any other target cannot.
const Supported = false

func openEngine(Config, string) (native, error) { return nil, ErrReplicaNeedsCGO }

func refusedLocally(error) bool { return false }
