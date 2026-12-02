package unparsedimage

import (
	"context"

	"go.podman.io/image/v5/internal/private"
	"go.podman.io/image/v5/internal/signature"
	"go.podman.io/image/v5/types"
)

// wrapped provides the private.UnparsedImage operations
// for an object that only implements types.UnparsedImage
type wrapped struct {
	types.UnparsedImage
}

// FromPublic(unparsed) returns an object that provides the private.UnparsedImage API
func FromPublic(unparsed types.UnparsedImage) private.UnparsedImage {
	if unparsed2, ok := unparsed.(private.UnparsedImage); ok {
		return unparsed2
	}
	return &wrapped{
		UnparsedImage: unparsed,
	}
}

// ManifestWithDetails is like ImageSource.GetManifestWithDetails, but:
// - the result is cached; it is OK to call this however often you need.
// - MIMEType is set if it can be determined (even if the transport does not provide it)
// - SourceDigest is only set if it matches the contents (if the transport returns a non-matching one, it is ignored)
//
// Users of UnparsedImage are promised that this validates the image
// against either i.instanceDigest if set, or against a digest included in i.src.Reference.
func (w *wrapped) ManifestWithDetails(ctx context.Context) (private.ManifestDetails, error) {
	blob, mimeType, err := w.Manifest(ctx)
	if err != nil {
		return private.ManifestDetails{}, err
	}
	return private.ManifestDetails{
		Bytes:    blob,
		MIMEType: mimeType, // "" might be more appropriate but we don’t know that.
	}, nil
}

// UntrustedSignatures is like ImageSource.GetSignaturesWithFormat, but the result is cached; it is OK to call this however often you need.
func (w *wrapped) UntrustedSignatures(ctx context.Context) ([]signature.Signature, error) {
	sigs, err := w.Signatures(ctx)
	if err != nil {
		return nil, err
	}
	res := []signature.Signature{}
	for _, sig := range sigs {
		res = append(res, signature.SimpleSigningFromBlob(sig))
	}
	return res, nil
}
