package unsubscriber

import (
	"regexp"
	"strings"

	"github.com/unsubz/unsubz/src/domain/models"
)

// ParseListUnsubscribe extracts List-Unsubscribe header values.
// Format per RFC 8058: <https://url>, <mailto:addr?subject=...>
func ParseListUnsubscribe(headers map[string]string) *models.ListUnsubscribe {
	lu := headers["list-unsubscribe"]
	if lu == "" {
		lu = headers["List-Unsubscribe"]
	}
	if lu == "" {
		return nil
	}

	result := &models.ListUnsubscribe{}
	mailtoRE := regexp.MustCompile(`<mailto:([^>]+)>`)
	urlRE := regexp.MustCompile(`<https?://[^>]+>`)

	for _, m := range mailtoRE.FindAllStringSubmatch(lu, -1) {
		if len(m) > 1 {
			result.Mailto = "mailto:" + m[1]
			break
		}
	}

	for _, m := range urlRE.FindAllString(lu, -1) {
		url := strings.Trim(m, "<>")
		if url != "" {
			result.URLs = append(result.URLs, url)
		}
	}

	// One-click: List-Unsubscribe-Post: List-Unsubscribe=One-Click
	post := headers["list-unsubscribe-post"]
	if post == "" {
		post = headers["List-Unsubscribe-Post"]
	}
	result.OneClick = strings.Contains(post, "One-Click")
	if result.OneClick && len(result.URLs) > 0 {
		result.OneClickURL = result.URLs[0]
	}

	if result.Mailto == "" && len(result.URLs) == 0 {
		return nil
	}
	return result
}
