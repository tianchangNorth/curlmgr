package source

import "fmt"

func RepoParts(repo string) (owner, name string, err error) {
	in, err := Parse(repo)
	if err != nil {
		return "", "", err
	}
	if in.Kind != KindGitHub {
		return "", "", fmt.Errorf("not a github repo: %s", repo)
	}
	for i := 0; i < len(in.Repo); i++ {
		if in.Repo[i] == '/' {
			return in.Repo[:i], in.Repo[i+1:], nil
		}
	}
	return "", "", fmt.Errorf("invalid github repo: %s", repo)
}
