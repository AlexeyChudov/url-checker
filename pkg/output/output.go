package output

import (
	"fmt"
	"io"

	"github.com/AlexeyChudov/url-checker/pkg/checker"
)

func PrintResult(w io.Writer, r checker.UrlResult) {
	if r.Err != nil {
		w.Write([]byte(fmt.Sprintf("Failed to make request: %v\n", r.Err.Error())))
	} else {
		w.Write([]byte(fmt.Sprintf("Results for URL: %s\n", r.Url)))
		w.Write([]byte(fmt.Sprintf("Status %v\n", r.Status)))
		w.Write([]byte(fmt.Sprintf("Ping %s \n", r.Ping)))
	}

}
