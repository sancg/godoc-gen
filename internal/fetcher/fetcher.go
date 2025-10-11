package fetcher

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func Fetch(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	peek, err := peekContent(resp.Body, 1024)
	if err != nil {
		return "", err
	}
	fmt.Printf("Content Preview:\n %.100s...\n", string(peek))

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

func peekContent(rc io.ReadCloser, limit int64) ([]byte, error) {
	b := make([]byte, limit)
	read, _ := io.ReadFull(rc, b)

	f, err := os.Create("default.txt")
	if err != nil {
		return nil, fmt.Errorf("file wasn't created")
	}
	r := strings.NewReader(string(b[:read]))
	result, err := io.CopyN(f, r, limit)
	if err != nil {
		return nil, fmt.Errorf("couldn't copy to src")
	}

	fmt.Printf("Peek file: %d\n", result)
	return b[:read], nil
}
