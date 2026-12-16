// Package linux_amd64_musl holds the prebuilt face-core v0.3.0 static library for linux-amd64-musl.
// It is linked through github.com/hasandotprayoga/face-core-go/facecore; do not import it directly.
package linux_amd64_musl

/*
#cgo LDFLAGS: -L${SRCDIR} -lface_core_ffi -lm -ldl -lpthread
*/
import "C"
