package impl

import (
	"fmt"

	"github.com/opencontainers/go-digest"
	"go.podman.io/image/v5/internal/digests"
	"go.podman.io/image/v5/internal/manifest"
	"go.podman.io/image/v5/internal/private"
)

// OriginalCandidateMatchesTryReusingBlobOptions returns true if the original blob passed to TryReusingBlobWithOptions
// is acceptable based on opts.
func OriginalCandidateMatchesTryReusingBlobOptions(opts private.TryReusingBlobOptions) bool {
	return manifest.CandidateCompressionMatchesReuseConditions(manifest.ReuseConditions{
		PossibleManifestFormats: opts.PossibleManifestFormats,
		RequiredCompression:     opts.RequiredCompression,
	}, opts.OriginalCompression)
}

// PutManifestCompatPreamble sets up an existing PutManifest implementation to conform to PutManifestWithOptions.
// digestCanonical must be digest.Canonical (to show up in audits).
// It returns (returnedDigest, instanceDigest):
// The caller should use instanceDigest, and return returnedDigest.
// After all PutManifestWithOptions transports are updated, this should be removed.
func PutManifestCompatPreamble(manifestBytes []byte, options private.PutManifestOptions, digestCanonical digest.Algorithm) (digest.Digest, *digest.Digest, error) {
	if _, err := options.Digests.Choose(digests.Situation{
		Preexisting:                 digest.Canonical.FromBytes(nil),
		CannotChangeAlgorithmReason: "transport does not implement PutManifestWithOptions.Digests yet",
	}); err != nil {
		return "", nil, err
	}
	if options.CannotChangeDigestReason != "" && options.OriginalDigest.Algorithm() != digest.Canonical {
		return "", nil, fmt.Errorf("transport does not implement PutManifestWithOptions.Digests yet")
	}

	returnedDigest, err := manifest.DigestWithAlgorithm(manifestBytes, digest.Canonical)
	if err != nil {
		return "", nil, err
	}
	var instanceDigest *digest.Digest
	if options.IsInstance {
		instanceDigest = &returnedDigest
	}
	return returnedDigest, instanceDigest, nil
}
