package pkg

import (
	"net/http"
	"time"
)

// 判断这个链接是否能够正常访问

func CheckUrl(url string) bool {
	client := http.Client{
		Timeout: time.Second * 2,
	}
	resp, err := client.Get(url)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 400
}
