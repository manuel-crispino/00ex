package main

import (
	"fmt"
	"os"

	"github.com/manuel-crispino/00ex/helper"
)

func main() {
	data, err := os.ReadFile("data/problems.csv")
	if err != nil {
		fmt.Println(err)
		return
	}

	questions, answers := helper.GetData(data)
	quizList := []helper.Quiz{{Question: questions, Answer: answers}}

	helper.StartQuiz(quizList)
}
