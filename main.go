package main

import (
    "fmt"
    "math"
)

// Объявление структуры
type Circle struct {
    radius float64
}

// Метод для структуры Circle
func (c Circle) Area() float64 {
    return math.Pi * c.radius * c.radius
}

// Функция с возвращаемым значением и условием
func isEven(num int) bool {
    return num%2 == 0
}

func main() {
    // Базовый вывод
    fmt.Println("Добро пожаловать в Go!")

    // Объявление переменных
    const name = "Иван"
    age := 25
    fmt.Printf("Меня зовут %s, мне %d лет\n", name, age)

    // Условные операторы
    if isEven(age) {
        fmt.Println("Возраст четный")
    } else {
        fmt.Println("Возраст нечетный")
    }

    // Цикл (только for)
    fmt.Print("Квадраты чисел: ")
    for i := 1; i <= 3; i++ {
        fmt.Printf("%d ", i*i)
    }
    fmt.Println()

    // Слайс (динамический массив)
    fruits := []string{"яблоко", "апельсин", "банан"}
    fruits = append(fruits, "киви")
    
    fmt.Println("Фрукты:")
    for index, value := range fruits {
        fmt.Printf("%d: %s\n", index, value)
    }

    // Работа со структурой
    circle := Circle{radius: 5}
    fmt.Printf("Площадь круга: %.2f\n", circle.Area())

    // Указатели
    pointer := &circle
    fmt.Printf("Радиус круга: %.2f\n", pointer.radius)

    // Вызов функции с несколькими возвращаемыми значениями
    result, remainder := divide(10, 3)
    fmt.Printf("10 / 3 = %d (остаток %d)\n", result, remainder)
}

// Функция с несколькими возвращаемыми значениями
func divide(a, b int) (int, int) {
    return a / b, a % b
}