package utils

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// func GetLeaveGroupCurl(page *rod.Page) {
// 	page = page.MustNavigate("https://web.facebook.com/groups/joins/?nav_source=tab&ordering=viewer_added").MustWaitLoad().MustWaitDOMStable()

// 	page.MustElements(`div[aria-label="More"]`)[0].MustClick()

// 	page.MustWaitLoad().MustWaitDOMStable()

// 	var leaveGroupMenuItem *rod.Element

// 	for _, item := range page.MustElements(`div[role="menuitem"]`) {
// 		if item.MustText() == "Leave group" {
// 			leaveGroupMenuItem = item
// 			break
// 		}
// 	}

// 	leaveGroupMenuItem.MustClick()
// 	page.MustWaitLoad().MustWaitDOMStable()

// 	page.MustElement(`div[aria-label="Leave group"]`).MustClick()
// 	page.MustWaitLoad().MustWaitDOMStable()
// 	time.Sleep(3 * time.Second)
// }

// GetLeaveGroupCurl navigates to the joined groups page, triggers the leave flow
// for the first group in the list, intercepts the GroupCometLeaveForumMutation
// GraphQL request, and returns it as a curl string.
// The returned curl can be passed directly into ParseCurl to refresh session tokens.
func GetLeaveGroupCurl(page *rod.Page) string {
	var capturedCurl string

	page = page.MustNavigate("https://web.facebook.com/groups/joins/?nav_source=tab&ordering=viewer_added").MustWaitLoad().MustWaitDOMStable()
	page.Activate()

	router := page.HijackRequests()
	defer router.MustStop()

	router.MustAdd("*", func(ctx *rod.Hijack) {
		req := ctx.Request

		// Only XHR / Fetch
		if req.Type() != proto.NetworkResourceTypeXHR &&
			req.Type() != proto.NetworkResourceTypeFetch {
			ctx.ContinueRequest(&proto.FetchContinueRequest{})
			return
		}

		urlStr := req.URL().String()

		// Only Facebook GraphQL
		if !strings.Contains(urlStr, "graphql") {
			ctx.ContinueRequest(&proto.FetchContinueRequest{})
			return
		}

		// Log the request
		fmt.Printf("➡️ GraphQL request: %s %s\n", req.Method(), urlStr)

		// Get request body
		body := req.Body()
		if len(body) > 0 {
			fmt.Printf("Request body (%d bytes)\n", len(body))

			// Get cookies from page
			cookies := page.MustCookies()
			var cookieStr string
			for _, c := range cookies {
				if cookieStr != "" {
					cookieStr += "; "
				}
				cookieStr += c.Name + "=" + c.Value
			}
			cookieLine := fmt.Sprintf("  -b '%s'", cookieStr)

			// Generate full curl command
			curlCmd := "curl 'https://web.facebook.com/api/graphql/' \\"

			// Normalize headers to map[string]string so we can safely add/modify values
			origHeaders := req.Headers()
			norm := make(map[string]string)
			for k, v := range origHeaders {
				norm[strings.ToLower(k)] = v.String()
			}

			// Add missing headers only if not present
			if _, ok := norm["accept-language"]; !ok {
				norm["accept-language"] = "en-US,en;q=0.9"
			}
			if _, ok := norm["priority"]; !ok {
				norm["priority"] = "u=1, i"
			}
			if _, ok := norm["sec-fetch-dest"]; !ok {
				norm["sec-fetch-dest"] = "empty"
			}
			if _, ok := norm["sec-fetch-mode"]; !ok {
				norm["sec-fetch-mode"] = "cors"
			}
			if _, ok := norm["sec-fetch-site"]; !ok {
				norm["sec-fetch-site"] = "same-origin"
			}

			// Log the friendly name if present
			opName := norm["x-fb-friendly-name"]
			if opName == "" {
				fmt.Println("🔎 GraphQL friendly name: (none)")
			} else {
				fmt.Printf("🔎 GraphQL friendly name: %s\n", opName)
			}

			// Only process the leave mutation
			if opName != "GroupCometLeaveForumMutation" {
				fmt.Printf("⏭️  Skipping op: %s\n", opName)
				ctx.ContinueRequest(&proto.FetchContinueRequest{})
				return
			}

			fmt.Println("✅ Matched GroupCometLeaveForumMutation — building curl...")

			// Header order to match template
			headerOrder := []string{
				"accept",
				"accept-language",
				"content-type",
				"origin",
				"priority",
				"referer",
				"sec-ch-prefers-color-scheme",
				"sec-ch-ua",
				"sec-ch-ua-full-version-list",
				"sec-ch-ua-mobile",
				"sec-ch-ua-model",
				"sec-ch-ua-platform",
				"sec-ch-ua-platform-version",
				"sec-fetch-dest",
				"sec-fetch-mode",
				"sec-fetch-site",
				"user-agent",
				"x-asbd-id",
				"x-fb-friendly-name",
				"x-fb-lsd",
			}
			var headerLines []string
			for _, displayKey := range headerOrder {
				if val, ok := norm[displayKey]; ok && val != "" {
					if displayKey == "content-type" {
						headerLines = append(headerLines, fmt.Sprintf("  -H '%s: %s' \\", displayKey, val))
						headerLines = append(headerLines, cookieLine+" \\")
					} else {
						headerLines = append(headerLines, fmt.Sprintf("  -H '%s: %s' \\", displayKey, val))
					}
				}
			}
			for _, h := range headerLines {
				curlCmd += "\n" + h
			}
			curlCmd += fmt.Sprintf("\n  --data-raw '%s'", string(body))

			// Capture the curl command
			capturedCurl = curlCmd
			fmt.Println("✅ curl captured successfully")

			// Save to file
			if err := os.WriteFile("leave_group_curl.txt", []byte(curlCmd+"\n\n"), 0644); err != nil {
				fmt.Printf("❌ Error writing to file: %v\n", err)
			} else {
				fmt.Println("💾 curl saved to leave_group_curl.txt")
			}
		}

		ctx.ContinueRequest(&proto.FetchContinueRequest{})
	})

	go router.Run()

	// Small delay to ensure router is listening before we trigger the UI
	time.Sleep(500 * time.Millisecond)

	// --- Trigger the leave flow ---
	fmt.Println("🖱️  Clicking More menu...")
	page.MustElements(`div[aria-label="More"]`)[0].MustClick()
	page.MustWaitLoad().MustWaitDOMStable()

	fmt.Println("🔍 Looking for Leave group menu item...")
	for _, item := range page.MustElements(`div[role="menuitem"]`) {
		text := item.MustText()
		fmt.Printf("   menu item: %q\n", text)
		if text == "Leave group" {
			fmt.Println("🖱️  Clicking Leave group...")
			item.MustClick()
			break
		}
	}
	page.MustWaitLoad().MustWaitDOMStable()

	fmt.Println("🖱️  Clicking confirm Leave group button...")
	fmt.Println(page.MustElement(`div[aria-label="Leave Group"]`).MustHTML())
	page.MustElement(`div[aria-label="Leave Group"]`).MustClick()
	page.MustWaitLoad().MustWaitDOMStable()

	// Wait for the mutation to be captured
	fmt.Println("⏳ Waiting for GroupCometLeaveForumMutation to fire...")
	time.Sleep(5 * time.Second)

	if capturedCurl == "" {
		fmt.Println("⚠️  capturedCurl is empty — mutation may not have fired")
	}

	return capturedCurl
}
