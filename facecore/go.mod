module github.com/hasandotprayoga/face-core-go/facecore

go 1.24

require (
	github.com/hasandotprayoga/face-core-go/darwin-arm64 v0.3.3
	github.com/hasandotprayoga/face-core-go/darwin-amd64 v0.3.3
	github.com/hasandotprayoga/face-core-go/linux-amd64 v0.3.3
	github.com/hasandotprayoga/face-core-go/linux-arm64 v0.3.3
	github.com/hasandotprayoga/face-core-go/linux-amd64-musl v0.3.3
	github.com/hasandotprayoga/face-core-go/linux-arm64-musl v0.3.3
)

// Downloaded third-party models without asking the user to accept their terms.
retract v0.2.0
