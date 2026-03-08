package main

import (
	"fmt"
	"leave-groups/utils"
)

func main() {
	browser, page := utils.LoginToFacebook()

	fetchGroupsCurl := utils.GetFetchGroupsCurl(page)
	fmt.Println("=========FETCH GROUPS CURL==============")
	fmt.Println(fetchGroupsCurl)

	leaveGroupCurl := utils.GetLeaveGroupCurl(page)
	fmt.Println("=========LEAVE GROUP CURL==============")
	fmt.Println(leaveGroupCurl)

	if fetchGroupsCurl == "" {
		panic("Fetch Groups Curl is empty")
	}

	if leaveGroupCurl == "" {
		panic("Leave Group Curl is empty")
	}

	page.MustClose()
	browser.MustClose()

	err := utils.UpdateFetchGroupsConfigFromCurl(fetchGroupsCurl)
	if err != nil {
		fmt.Printf("❌ Error updating config: %v\n", err)
		return
	}

	groups, err := utils.ExtractAllGroups()
	if err != nil {
		fmt.Printf("❌ Error extracting groups: %v\n", err)
		return
	}

	utils.PrintGroupResults(groups)

	session, err := utils.ParseLeaveGroupCurl(leaveGroupCurl)
	if err != nil {
		panic(fmt.Errorf("failed to parse curl: %w", err))
	}

	for _, group := range groups {
		fmt.Println("Leaving Group:", group)
		fmt.Println()
		body, err := utils.LeaveGroup(session, group.ID)

		if err != nil {
			panic(err)
		}

		fmt.Println(body)
		fmt.Println("================================================================================")
	}
}
