package main

import (
	"fmt"
	"strings"
)

func margetowwords(word1 string, words2 string) string {

	var finalwrods strings.Builder

	n1 := len(word1)
	n2 := len(words2)

	maxlent := max(n1, n2)

	for i := 0; i < maxlent; i++ {

		if i < n1 {

			finalwrods.WriteByte(word1[i])
		}

		if i < n2 {

			finalwrods.WriteByte(words2[i])
		}

	}

	return finalwrods.String()

}

func canBeEqual(s1 string, s2 string) bool {

	if len(s1) != 4 || len(s2) != 4 {
		return false
	}



		inverted := s2[2:] + s2[ :2]

	return s1 == inverted
}

func main() {

	word1 := "hhll"
	word2 := "llhh"

	marged := margetowwords(word1, word2)

	ismatch := canBeEqual(word1, word2)

	if ismatch {
		fmt.Println(" yes ")
	} else {

		fmt.Println(" not ")
	}

	fmt.Printf("marged word : %v ", marged)

}
