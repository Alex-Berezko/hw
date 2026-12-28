package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Task struct {
	ID     int
	name   string
	status string
}

var allTask []Task

var ErrEmptyTitle = errors.New("Hазвание задачи не может быть пустым")
var ErrTitleTooLong = errors.New("Hазвание задачи не может быть длиннее 100 символов")
var ErrInvalidStatus = errors.New("Hедопустимый статус задачи")

func main() {

	task1 := Task{1, "Создать в коде несколько задач (хардкод)", "новая"}
	task2 := Task{2, "Реализовать вывод списка всех задач в консоль", "в работе"}
	task3 := Task{3, "Реализовать фильтрацию задач по статусу", "завершена"}
	scanner := bufio.NewScanner(os.Stdin)
	allTask = []Task{task1, task2, task3}
	AllTasks(allTask)
	Menu(allTask, scanner)

}

func FilteringStatus(task []Task, scanner *bufio.Scanner) {
	result := []string{}

	fmt.Println("Вы вошли в меню фильтрования по статусу")
	fmt.Println("Новая, в работе, завершена")

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			fmt.Println("Ошибка чтения:", err)
		}
	}

	for i := 0; i < len(task); i++ {
		if task[i].status == strings.ToLower(scanner.Text()) {
			result = append(result, task[i].name)
		}
	}
	if len(result) != 0 {
		fmt.Printf("cписок задач - %s\n", result)
	} else {
		fmt.Println("Задачи с таким статусом не найдены")
		fmt.Println("Доступные статусы: новая, в работе, завершена")
	}
}

func AllTasks(task []Task) {
	for i := 0; i < len(task); i++ {
		fmt.Printf("номер %v, название %s,  статус %s\n", task[i].ID, task[i].name, task[i].status)
	}
}

func Menu(allTask []Task, scanner *bufio.Scanner) {

	for {
		fmt.Println("Меню:")
		fmt.Println("1. Показать все")
		fmt.Println("2. Фильтровать по статусу")
		fmt.Println("3. Добавть новую задачу")
		fmt.Println("4. Изменить статус задачи")
		fmt.Println("5. Выйти")
		fmt.Println("Введите число:")

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println("Ошибка чтения:", err)
			}
			return
		}

		switch scanner.Text() {
		case "1":
			AllTasks(allTask)
		case "2":
			FilteringStatus(allTask, scanner)
		case "3":
			allTask = AddNewTasks(allTask, scanner)
		case "4":
			UpdateTackStatus(allTask, scanner)
		case "5":
			os.Exit(0)
		}
	}

}

func AddNewTasks(all []Task, scanner *bufio.Scanner) []Task {

	maxID := 0
	for _, task := range all {
		if maxID < task.ID {
			maxID = task.ID
		}
	}

	for {
		fmt.Println("Название задачи")
		if !scanner.Scan() {
			return all
		}
		NewText := scanner.Text()

		fmt.Println("Введите статус")
		if !scanner.Scan() {
			return all
		}
		NewStatus := strings.ToLower(strings.TrimSpace(scanner.Text()))

		if err := ValidateTask(NewText, NewStatus); err != nil {
			switch {
			case errors.Is(err, ErrEmptyTitle):
				fmt.Println("Введите название задачи")
			case errors.Is(err, ErrTitleTooLong):
				fmt.Println("Сократите название задачи до 100 символов")
			case errors.Is(err, ErrInvalidStatus):
				fmt.Println("Выберите статус: новая, в работе или завершена")
			default:
				fmt.Println("Ошибка проверки задачи")
				fmt.Println(err)

			}
			fmt.Println("Попробуйте ещё раз")
			continue
		}
		return append(all, Task{maxID + 1, NewText, NewStatus})
	}

}

func ValidateTask(title, status string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return fmt.Errorf("поле названия не заполнено: %w", ErrEmptyTitle)
	}

	if utf8.RuneCountInString(title) > 100 {
		return fmt.Errorf("поле названия %s : %w", title, ErrTitleTooLong)

	}

	switch status {
	case "новая", "в работе", "завершена":
		return nil
	default:
		return fmt.Errorf("статус %s : %w", status, ErrInvalidStatus)
	}

}

func UpdateTackStatus(all []Task, scanner *bufio.Scanner) {

	fmt.Println("Введите номер задачи")
	if !scanner.Scan() {
		return
	}
	id, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil {
		fmt.Println("Введите номер задачи числом")
		return
	}

	index := -1

	for i, task := range all {
		if task.ID == id {
			index = i
			break
		}
	}
	if index == -1 {
		fmt.Println("Задачи с таким номер нет")
		return
	}
	for {
		fmt.Println("Введите новый статус")
		if !scanner.Scan() {
			return
		}
		updateStatus := strings.TrimSpace(strings.ToLower(scanner.Text()))
		switch updateStatus {
		case "новая", "в работе", "завершена":
			all[index].status = updateStatus
			return
		default:
			fmt.Println("Выберите статус: новая, в работе или завершена")
		}

	}

}
