package impl

import (
	"fmt"

	"github.com/opencontainers/go-digest"
	"go.podman.io/image/v5/internal/digests"
	"go.podman.io/image/v5/internal/manifest"
	"go.podman.io/image/v5/internal/private"
	compressiontypes "go.podman.io/image/v5/pkg/compression/types"
	"go.podman.io/image/v5/types"
)

// ReasonWhyOriginalCandidateDoesNotMatchTryReusingBlobOptions returns "" if the original blob passed to TryReusingBlobWithOptions
// is acceptable based on opts, or a reason (perhaps suitable for debug logs) if it is not.
func ReasonWhyOriginalCandidateDoesNotMatchTryReusingBlobOptions(info types.BlobInfo, opts private.TryReusingBlobOptions) string {
	if !manifest.CandidateCompressionMatchesReuseConditions(manifest.ReuseConditions{
		PossibleManifestFormats: opts.PossibleManifestFormats,
		RequiredCompression:     opts.RequiredCompression,
	}, opts.OriginalCompression) {
		return fmt.Sprintf("compression %s does not match required %s or MIME types %#v",
			optionalCompressionName(opts.OriginalCompression), optionalCompressionName(opts.RequiredCompression), opts.PossibleManifestFormats)
	}

	situation := digests.Situation{
		Preexisting: info.Digest,
	}
	if !opts.CanSubstitute {
		situation.CannotChangeAlgorithmReason = "in TryReusingBlobWithOptions, substitution is not allowed"
	}
	digestAlgorithm, err := opts.Digests.Choose(situation)
	if err != nil {
		return "no suitable digest algorithm found: " + err.Error()
	}
	if info.Digest.Algorithm() != digestAlgorithm {
		// This does not rule out the hypothetical case where the transport can match a blob by info.Digest
		// and provide a digest using the desired algorithm; but in that case the transport must return the
		// other digest, using the desired algorithm, i.e. the original candidate alone is not acceptable.
		// In practice, we are not planning to support matching across algorithms anyway.
		return fmt.Sprintf("source digest %s does not match preferred %s", info.Digest.Algorithm(), digestAlgorithm)
	}
	return ""
}

func optionalCompressionName(algo *compressiontypes.Algorithm) string {
	if algo != nil {
		return algo.Name()
	}
	return "nil"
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
