package request

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequestLineParse(t *testing.T) {
	t.Run("Good GET Request line", func(t *testing.T) {
		r, err := RequestFromReader(strings.NewReader("GET / HTTP/1.1\r\n\r\n"))
		require.NoError(t, err)
		require.NotNil(t, r) // <-- NotNil, не Nil!
		assert.Equal(t, "GET", r.RequestLine.Method)
		assert.Equal(t, "/", r.RequestLine.RequestTarget)
		assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
	})

	t.Run("Good GET Request line with path", func(t *testing.T) {
		r, err := RequestFromReader(strings.NewReader("GET /coffee HTTP/1.1\r\n\r\n"))
		require.NoError(t, err)
		require.NotNil(t, r)
		assert.Equal(t, "GET", r.RequestLine.Method)
		assert.Equal(t, "/coffee", r.RequestLine.RequestTarget)
		assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
	})

	t.Run("Invalid number of parts", func(t *testing.T) {
		_, err := RequestFromReader(strings.NewReader("/coffee HTTP/1.1\r\n\r\n"))
		require.Error(t, err)
	})

	t.Run("Good POST Request", func(t *testing.T) {
		r, err := RequestFromReader(strings.NewReader("POST /api/users HTTP/1.1\r\n\r\n"))
		require.NoError(t, err)
		assert.Equal(t, "POST", r.RequestLine.Method)
		assert.Equal(t, "/api/users", r.RequestLine.RequestTarget)
	})
}
