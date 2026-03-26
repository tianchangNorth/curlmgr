package source

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var repoPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

type Kind string

const (
	KindURL      Kind = "url"
	KindGitHub   Kind = "github"
	KindManifest Kind = "manifest"
)

type Input struct {
	Kind  Kind
	Name  string
	Repo  string
	URL   string
	Value string
}

func Parse(raw string) (Input, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return Input{}, fmt.Errorf("empty input")
	}
	if isURL(v) {
		return Input{Kind: KindURL, URL: v, Value: v}, nil
	}
	if repoPattern.MatchString(v) {
		parts := strings.Split(v, "/")
		return Input{Kind: KindGitHub, Repo: v, Name: parts[1], Value: v}, nil
	}
	if strings.Contains(v, "/") {
		return Input{}, fmt.Errorf("invalid repo format, expected owner/repo")
	}
	return Input{Kind: KindManifest, Name: v, Value: v}, nil
}

func isURL(v string) bool {
	u, err := url.Parse(v)
	if err != nil {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}
