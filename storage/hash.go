package storage

import (
	"crypto/md5"
	"fmt"
)

func getMD5(url string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(url)))[:8]
}
