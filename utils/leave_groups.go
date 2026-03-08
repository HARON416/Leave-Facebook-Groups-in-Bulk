package utils

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// CurlSession holds the session-specific values extracted from a fresh curl command.
// These are the values that rotate/expire and need to be refreshed periodically.
type CurlSession struct {
	// Form fields
	UserID  string // av, __user
	FbDtsg  string // fb_dtsg (CSRF token)
	Lsd     string // lsd (x-fb-lsd header too)
	Jazoest string // jazoest
	Rev     string // __rev, __spin_r
	SpinT   string // __spin_t
	Hsi     string // __hsi
	S       string // __s
	Dyn     string // __dyn
	Csr     string // __csr

	// Cookie fields
	Cookies string // full raw cookie string
}

// ParseCurl extracts session values from a raw curl command string.
func ParseLeaveGroupCurl(curlCmd string) (*CurlSession, error) {
	s := &CurlSession{}

	// --- Extract cookies from -b '...' or Cookie header ---
	cookieRe := regexp.MustCompile(`(?:-b\s+'([^']+)'|-H\s+'[Cc]ookie:\s*([^']+)')`)
	if m := cookieRe.FindStringSubmatch(curlCmd); m != nil {
		if m[1] != "" {
			s.Cookies = m[1]
		} else {
			s.Cookies = m[2]
		}
	}

	// --- Extract --data-raw body ---
	bodyRe := regexp.MustCompile(`--data-raw\s+'([^']+)'`)
	bodyMatch := bodyRe.FindStringSubmatch(curlCmd)
	if bodyMatch == nil {
		return nil, fmt.Errorf("could not find --data-raw in curl command")
	}
	rawBody := bodyMatch[1]

	parsed, err := url.ParseQuery(rawBody)
	if err != nil {
		return nil, fmt.Errorf("failed to parse body: %w", err)
	}

	pick := func(key string) string { return parsed.Get(key) }

	s.UserID = pick("av")
	s.FbDtsg = pick("fb_dtsg")
	s.Lsd = pick("lsd")
	s.Jazoest = pick("jazoest")
	s.Rev = pick("__rev")
	s.SpinT = pick("__spin_t")
	s.Hsi = pick("__hsi")
	s.S = pick("__s")
	s.Dyn = pick("__dyn")
	s.Csr = pick("__csr")

	if s.UserID == "" || s.FbDtsg == "" || s.Lsd == "" {
		return nil, fmt.Errorf("curl is missing critical fields (av/fb_dtsg/lsd) — make sure you copied the full curl")
	}

	return s, nil
}

// LeaveGroup leaves a Facebook group using the provided session values.
func LeaveGroup(session *CurlSession, groupID string) (string, error) {
	endpoint := "https://web.facebook.com/api/graphql/"

	formData := url.Values{}
	formData.Set("av", session.UserID)
	formData.Set("__aaid", "0")
	formData.Set("__user", session.UserID)
	formData.Set("__a", "1")
	formData.Set("__req", "2b")
	formData.Set("__hs", "20520.HCSV2:comet_pkg.2.1...0")
	formData.Set("dpr", "1")
	formData.Set("__ccg", "GOOD")
	formData.Set("__rev", session.Rev)
	formData.Set("__s", session.S)
	formData.Set("__hsi", session.Hsi)
	formData.Set("__dyn", session.Dyn)
	formData.Set("__csr", session.Csr)
	formData.Set("__comet_req", "15")
	formData.Set("fb_dtsg", session.FbDtsg)
	formData.Set("jazoest", session.Jazoest)
	formData.Set("lsd", session.Lsd)
	formData.Set("__spin_r", session.Rev)
	formData.Set("__spin_b", "trunk")
	formData.Set("__spin_t", session.SpinT)
	formData.Set("__crn", "comet.fbweb.CometGroupsJoinsRoute")
	formData.Set("fb_api_caller_class", "RelayModern")
	formData.Set("fb_api_req_friendly_name", "useGroupLeaveMutation")
	formData.Set("server_timestamps", "true")
	formData.Set("variables", fmt.Sprintf(
		`{"groupID":%q,"input":{"action_source":"COMET_GROUP_PAGE","attribution_id_v2":"GroupsCometJoinsRoot.react,comet.groups.joins,unexpected,1772971363088,967946,,,;GroupsCometCrossGroupFeedRoot.react,comet.groups.feed,tap_bookmark,1772971360675,923439,2361831622,,","group_id":%q,"readd_policy":"ALLOW_READD","actor_id":%q,"client_mutation_id":"3"},"ordering":["viewer_added"],"scale":1}`,
		groupID, groupID, session.UserID,
	))
	formData.Set("doc_id", "34177451238567284")

	req, err := http.NewRequest("POST", endpoint, strings.NewReader(formData.Encode()))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("accept", "*/*")
	req.Header.Set("accept-language", "en-US,en;q=0.9")
	req.Header.Set("content-type", "application/x-www-form-urlencoded")
	req.Header.Set("origin", "https://web.facebook.com")
	req.Header.Set("priority", "u=1, i")
	req.Header.Set("referer", "https://web.facebook.com/groups/joins/?nav_source=tab&ordering=viewer_added")
	req.Header.Set("sec-ch-prefers-color-scheme", "dark")
	req.Header.Set("sec-ch-ua", `"Not:A-Brand";v="99", "Google Chrome";v="145", "Chromium";v="145"`)
	req.Header.Set("sec-ch-ua-full-version-list", `"Not:A-Brand";v="99.0.0.0", "Google Chrome";v="145.0.7632.159", "Chromium";v="145.0.7632.159"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-model", "")
	req.Header.Set("sec-ch-ua-platform", "Linux")
	req.Header.Set("sec-ch-ua-platform-version", "")
	req.Header.Set("sec-fetch-dest", "empty")
	req.Header.Set("sec-fetch-mode", "cors")
	req.Header.Set("sec-fetch-site", "same-origin")
	req.Header.Set("user-agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/145.0.0.0 Safari/537.36")
	req.Header.Set("x-asbd-id", "359341")
	req.Header.Set("x-fb-friendly-name", "useGroupLeaveMutation")
	req.Header.Set("x-fb-lsd", session.Lsd)
	req.Header.Set("Cookie", session.Cookies)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	return string(body), nil
}
