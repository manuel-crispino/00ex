# Quiz in Go

This is my solution of an **educational project in Go** from [Gophercises](https://gophercises.com/)
 designed to learn and practice:

- Go syntax  
- Byte manipulation  
- Working with slices and structs  
- Organizing code into packages and modules  

## Project Structure

- 00-ex/
- ├─ go.mod
- ├─ main.go
- ├─ data/
- │ └─ problems.csv
- └─ helper/
- └─ helper.go

- `main.go` → Handles the main program flow: reading the CSV file, calling helper functions, and starting the quiz.  
- `helper/helper.go` → Contains all the helper functions (`GetData` to parse CSV, `StartQuiz` to run the quiz) and the `Quiz` struct.  
- `data/problems.csv` → Stores the questions and answers for the quiz.

## Features

- Modular design: main logic and helper functions separated  
- Reads questions and answers from a CSV file  
- Handles user input for answering questions  
- Simple and extensible quiz framework  

## Usage

1. Make sure Go is installed (1.24+ recommended).  
2. Place your CSV file in `data/problems.csv`. Each line should be in the format:

question,answer

3. Run the project:

```bash
go run main.go

``` 
Answer the questions in the terminal. The program will tell you if your answer is correct.

Notes: 
Currently supports single-word answers.

CSV parsing is manual; consider using encoding/csv for more robust handling.

Modular design allows you to expand the project easily with multiple quizzes, scoring, or timers.
