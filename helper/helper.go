package helper

import (
	"fmt"
)

type Quiz struct {
	Question []string
	Answer   []string
}

func StartQuiz(quizList []Quiz) {
	for i := 0; i < len(quizList[0].Question); i++ {

		fmt.Println("question = ", quizList[0].Question[i])
		var userAnswer string
		fmt.Scanf("%s", &userAnswer)
		if userAnswer == quizList[0].Answer[i] {
			fmt.Println("Correct!")
		} else {
			fmt.Println("Incorrect. answer = ", quizList[0].Answer[i])
		}
	}
}

func GetData(data []byte) (question []string, answer []string) {
	var questionDigit []byte
	var answerDigit []byte
	for i := 0; i < len(data); i++ {

		questionDigit = append(questionDigit, data[i])
		if data[i] == ',' {
			question = append(question, string(questionDigit[:len(questionDigit)-1]))
			questionDigit = []byte{}
			i++
			for i < len(data) && data[i] != '\n' {
				answerDigit = append(answerDigit, data[i])
				i++
			}
			answer = append(answer, string(answerDigit))
			answerDigit = []byte{}
		}
	}
	return
}
