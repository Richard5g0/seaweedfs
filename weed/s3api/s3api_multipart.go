package s3api

import (
	"io"
	"net/http"
	"strconv"
	"github.com/seaweedfs/seaweedfs/weed/s3api/s3err"
	"github.com/seaweedfs/seaweedfs/weed/util"
)

func (s3a *S3ApiServer) PutObjectPartHandler(w http.ResponseWriter, r *http.Request) {
	// ... existing setup code ...

	contentLengthStr := r.Header.Get("Content-Length")
	expectedBytes, _ := strconv.ParseInt(contentLengthStr, 10, 64)

	// Use io.LimitReader to ensure we don't read more than expected
	// and check the actual number of bytes written.
	written, err := io.Copy(writer, io.LimitReader(r.Body, expectedBytes))

	if err != nil {
		s3err.WriteErrorResponse(w, r, s3err.ErrInternalError)
		return
	}

	if written != expectedBytes {
		s3err.WriteErrorResponse(w, r, s3err.ErrIncompleteBody)
		return
	}

	// ... existing finalization code ...
}