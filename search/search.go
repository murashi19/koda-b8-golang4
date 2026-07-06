package search

import "strings"

func SearchPerson(users []string, keyword string) []string{
	result := []string {}

	for _, user := range users{
		if strings.EqualFold(user, keyword){
			result = append(result, user)
		}
		
	}
	
	return result
}