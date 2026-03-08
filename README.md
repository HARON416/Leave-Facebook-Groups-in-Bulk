# Facebook Leave Groups Utility

This small Go project automates the process of leaving every group you’ve joined on Facebook. It uses a real browser session to capture the GraphQL network requests required for fetching your joined groups and leaving them. Once the necessary requests are intercepted, the program can programmatically retrieve your group list and issue "leave" mutations for each group.

---

## 🧠 Overview

- Launches a real WebKit browser (via [go-rod](https://github.com/go-rod/rod)) and navigates to Facebook.
- The user logs in manually through the browser window.
- Two important GraphQL requests are intercepted and converted into `curl` commands:
  1. **All groups fetch** (`GroupsCometAllJoinedGroupsSectionPaginationQuery`) – used to list every group you have joined.
  2. **Leave group mutation** (`GroupCometLeaveForumMutation`) – used to leave a single group.
- The project parses the first `curl` to configure subsequent API calls and then iterates over all groups, leaving each one using the parsed session from the second `curl`.

> **Warning:** This program interacts directly with your Facebook account and uses internal GraphQL endpoints. Use at your own risk. Facebook can change these APIs at any time, and automating account actions may violate their terms of service.

---

## ✅ Prerequisites

1. **Go 1.18+** installed on your machine.
2. A Linux/macOS/Windows environment where go-rod can launch Chrome/Chromium.
3. A working Facebook account and willingness to log in manually when prompted.

Optional but helpful:

- Chrome or Chromium installed (required by rod).
- The program will automatically create a `browser_profile` directory in the project root to persist the browser profile across runs.

---

## 🛠 Setup and Installation

1. Clone this repository and navigate into it:
   ```bash
   git clone <repo-url> "Leave Groups" && cd "Leave Groups"
   ```
2. Download dependencies:
   ```bash
   go mod tidy
   ```
3. The `browser_profile/` directory will be created automatically when the program runs; no manual setup is required.

---

## 🚀 Running the Program

Execute the main binary:

```bash
go run main.go
```

The program will:

1. **Start a browser window** with a persistent profile inside `browser_profile/`. The program uses the name of the project folder (the current working directory) as an account identifier and computes a port number from it, ensuring multiple instances don’t collide.
2. Navigate to the Facebook groups page. If you’re not already logged in, you must log in manually. The program waits up to two minutes for you to authenticate.
3. Once logged in, the tool automatically scrolls the page to trigger the GraphQL request for your joined groups and saves the resulting `curl` command to `graphql_curls.txt`.
4. It then triggers the flow to leave the first group to capture a fresh `curl` command for the leave mutation, storing it in `leave_group_curl.txt`.
5. After both cURL commands are saved, the program parses them, extracts necessary cookies/headers/form data, and begins fetching all joined groups using the configured data.
6. A list of your groups is printed. For each group, the tool prints the group ID and name, then makes a leave request using the parsed leave mutation session data.

---

## 🗂 File Output

- `graphql_curls.txt`: Contains the raw `curl` command captured for fetching joined groups. You can inspect or reuse it manually if needed.
- `leave_group_curl.txt`: Contains the raw `curl` command captured for the leave-group mutation. This is parsed to refresh session values.

---

## 🧩 Key Components

| File                             | Responsibility                                                                                                             |
| -------------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| `main.go`                        | Orchestrates workflow: login, capture curls, update config, extract groups, leave each group.                              |
| `utils/login_to_facebook.go`     | Launches rod browser and handles manual login prompt.                                                                      |
| `utils/get_fetch_groups_curl.go` | Navigates to the groups page and hijacks GraphQL network traffic to capture the "fetch groups" request.                    |
| `utils/get_leave_group_curl.go`  | Triggers the UI interaction to leave the first group and captures the corresponding GraphQL mutation.                      |
| `utils/fetch_groups.go`          | Parses fetch-curl, builds GraphQL requests, paginates through all joined groups, prints and optionally serializes results. |
| `utils/leave_groups.go`          | Parses leave-curl into session tokens and performs the actual leave-group mutation for each group.                         |

---

## 🔧 Configuration

- The code auto-parses and stores a `CurlConfig` derived from the captured fetch groups `curl`. This includes headers, cookies, form data, and user-agent. It’s stored in memory (`currentConfig`) and used for all subsequent requests.
- The leave mutation `curl` is parsed for session-specific fields (`fb_dtsg`, `lsd`, etc.). These rotate frequently and must be refreshed whenever the program is run.

If you modify the GraphQL payloads or headers, update the parsing logic in their respective `utils` files.

---

## 📝 Example Output

```
Starting browser - Account: Leave Groups, Port: 9236
...login prompt...
🔎 GraphQL friendly name: GroupsCometAllJoinedGroupsSectionPaginationQuery
...curl saved to graphql_curls.txt...
✅ curl captured successfully
💾 curl saved to leave_group_curl.txt
✅ Configuration updated successfully!
   - User ID: 1000...
🚀 Starting Facebook Groups extraction with pagination...
📄 Fetching page 1...
✅ Found 20 groups on page 1
..pagination continues..
📊 EXTRACTION COMPLETE!
Total pages fetched: 3
Total groups found: 57

📋 ALL GROUP IDs AND NAMES:
  1. ID: 123456789012345 | GroupName1
  2. ID: 234567890123456 | GroupName2
   ...

🔢 GROUP IDs ONLY (for easy copying):
123456789012345
234567890123456
...

Leaving Group: {ID:123456789012345 Name:GroupName1 ...}
{response body from leave mutation}
================================================================================
... repeat for every group ...
```

---

## ⚠️ Limitations & Notes

- **Two-minute login timeout:** The program waits 120 seconds for you to sign in after the browser is opened. You can extend this in `LoginToFacebook()` if desired.
- **GraphQL endpoint changes:** If Facebook changes the internal GraphQL schema or headers, the interceptors and parsing may break. Be prepared to update `GetFetchGroupsCurl`/`GetLeaveGroupCurl` and parsing logic accordingly.
- **Anti-bot detection:** Frequent automated GraphQL calls may trigger rate limiting or security checks. The code inserts a 2-second delay between page requests during group fetching to reduce the risk.
- **Legal/TOS:** This is for educational/utility purposes only. Automating actions on Facebook might violate their terms of service.

---

## 📦 Extending the Project

You can adapt this tool to perform other GraphQL operations by

1. Performing the action manually in the browser while the interceptor is running.
2. Capturing the request(s) and copying the resulting `curl` command.
3. Adding new parsing or helper functions similar to the existing ones.

For example, adding a "mute group" or "archive group" feature would follow the same pattern.

---

## 🧹 Cleaning Up

To start fresh, you can remove the `browser_profile/` directory (this will discard any saved cookies).

---

## 🗣 Questions or Improvements

Feel free to open issues, send pull requests, or reach out if you need help adapting the tool. Contributions welcome!

---

\_Created by Haron

---

**Need help or want a custom automation tool?** Contact me:

- WhatsApp: +254718448461
- Email: haronkibetrutoh@gmail.com
# Leave-Facebook-Groups-in-Bulk
