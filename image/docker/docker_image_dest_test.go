package docker

import (
	"bufio"
	"bytes"
	"net/http"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.podman.io/image/v5/internal/private"
)

var _ private.ImageDestination = (*dockerImageDestination)(nil)

func TestIterateOCITags(t *testing.T) {
	for _, c := range []struct {
		headers  http.Header
		expected []string
	}{
		{http.Header{}, nil},
		{http.Header{http.CanonicalHeaderKey("non-oci-tag"): {"value"}}, nil},
		{http.Header{http.CanonicalHeaderKey("OCI-Tag"): {"tag-value"}}, []string{"tag-value"}},
		{http.Header{http.CanonicalHeaderKey("OCI-Tag"): {"tag1, tag2", "tag3"}}, []string{"tag1", "tag2", "tag3"}},
		{http.Header{http.CanonicalHeaderKey("OCI-Tag"): {" \t tag1 \t , \t tag2 \t "}}, []string{"tag1", "tag2"}},
	} {
		seq := iterateOCITag(c.headers)
		res := slices.Collect(seq)
		assert.Equal(t, c.expected, res)
	}
}

func TestIsManifestInvalidError(t *testing.T) {
	// Sadly only a smoke test; this really should record all known errors exactly as they happen.

	// docker/distribution 2.1.1 when uploading to a tag (because it can’t find a matching tag
	// inside the manifest)
	response := "HTTP/1.1 400 Bad Request\r\n" +
		"Connection: close\r\n" +
		"Content-Length: 79\r\n" +
		"Content-Type: application/json; charset=utf-8\r\n" +
		"Date: Sat, 14 Aug 2021 19:27:29 GMT\r\n" +
		"Docker-Distribution-Api-Version: registry/2.0\r\n" +
		"\r\n" +
		"{\"errors\":[{\"code\":\"TAG_INVALID\",\"message\":\"manifest tag did not match URI\"}]}\n"
	resp, err := http.ReadResponse(bufio.NewReader(bytes.NewReader([]byte(response))), nil)
	require.NoError(t, err)
	defer resp.Body.Close()
	err = registryHTTPResponseToError(resp)

	res := isManifestInvalidError(err)
	assert.True(t, res, "%#v", err)
}
