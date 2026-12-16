// Package linux_arm64 holds the prebuilt face-core v0.3.4 static library for linux-arm64.
// It is linked through github.com/hasandotprayoga/face-core-go/facecore; do not import it directly.
package linux_arm64

/*
#cgo LDFLAGS: -L${SRCDIR} -lface_core_ffi -lm -ldl -lpthread
*/
import "C"
