package common

import (
	"fmt"
	"net/url"
	"strings"
)

type ImageSubstitute struct {
	proxy string
}

func (a *ImageSubstitute) Description() string {
	v := "docker proxy substitute %s"
	if len(a.proxy) > 0 {
		return fmt.Sprintf(v, a.proxy)
	}
	return fmt.Sprintf(v, "is disabled")
}

func (a *ImageSubstitute) Substitute(image string) (string, error) {
	var err error
	if len(a.proxy) > 0 && !strings.HasPrefix(image, a.proxy) {
		image, err = url.JoinPath(a.proxy, image)
		if err != nil {
			return "", err
		}
	}
	return image, nil
}
