// Package darwin_amd64 holds the prebuilt face-core v0.3.0 static library for darwin-amd64.
// It is linked through github.com/hasandotprayoga/face-core-go/facecore; do not import it directly.
package darwin_amd64

/*
#cgo LDFLAGS: -L${SRCDIR} -lface_core_ffi
*/
import "C"
