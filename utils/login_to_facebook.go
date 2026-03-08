package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

func LoginToFacebook() (*rod.Browser, *rod.Page) {
	// Get current folder name as account identifier
	cwd, _ := os.Getwd()
	accountName := filepath.Base(cwd) // Uses folder name

	dir := filepath.Join(cwd, "browser_profile") // Consistent profile per folder

	hash := 0
	for _, c := range accountName {
		hash = hash*31 + int(c)
	}

	port := 9222 + (hash % 5000)

	fmt.Printf("Starting browser - Account: %s, Port: %d\n", accountName, port)

	url := "https://web.facebook.com/"

	u := launcher.NewUserMode().
		Leakless(true).
		NoSandbox(true).
		Headless(false).
		Devtools(false).
		UserDataDir(dir).
		Set("remote-debugging-port", fmt.Sprintf("%d", port)).
		Set("disable-notifications").
		MustLaunch()

	browser := rod.New().ControlURL(u).MustConnect().NoDefaultDevice()

	page := browser.MustPage(url).MustWaitLoad().MustWaitDOMStable().MustWindowMaximize()

	fmt.Println()

	if !page.MustHas(`div[aria-label="Your profile"]`) {
		fmt.Println("Login to Facebook in the browser window")

		for i := 120; i > 0; i-- {
			mins := i / 60
			secs := i % 60
			fmt.Printf("\rTime remaining: %02d:%02d", mins, secs)
			time.Sleep(1 * time.Second)
		}
		fmt.Println("\rTime remaining: 00:00")
	}

	return browser, page
}
