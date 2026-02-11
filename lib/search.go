package lib

import "strings"

func SearchPerson(users []string, keyword string) []string {
	var result []string

	for _, user := range users {
		if strings.Contains(strings.ToLower(user), strings.ToLower(keyword)) {
			result = append(result, user)
		}
	}

	return result
}