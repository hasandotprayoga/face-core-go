// Package linux_amd64 holds the prebuilt face-core v0.2.0 static library for linux-amd64.
// It is linked through github.com/hasandotprayoga/face-core-go/facecore; do not import it directly.
package linux_amd64

/*
#cgo LDFLAGS: -L${SRCDIR} -lface_core_ffi -lm -ldl -lpthread
*/
import "C"
