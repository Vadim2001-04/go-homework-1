package main

import (
	"fmt"
	"os"
	"runtime"
)

func main() {
	// Получаем имя пользователя из переменной окружения
	username := os.Getenv("USER")

	// Для Windows используем USERNAME, если USER отсутствует
	if username == "" {
		username = os.Getenv("USERNAME")
	}

	if username == "" {
		username = "неизвестный пользователь"
	}
