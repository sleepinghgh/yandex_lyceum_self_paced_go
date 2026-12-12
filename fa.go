package main

// 	"time"
// )

// №1
// func main() {
// 	var s string
// 	fmt.Scan(&s)
// 	layout := "2006-01-02/15:31:10"
// 	t, err := time.Parse(layout, s)
// 	if err != nil {
// 		return
// 	}
// 	hours := t.Hour()
// 	min := t.Minute()
// 	fmt.Printf("Текущее время %d часов, %d минут. Ты точно не забыл про важные дела на сегодня?\n", hours, min)
// }

// №2
// func main() {
// 	var s1, s2 string
// 	fmt.Scan(&s1)
// 	fmt.Scan(&s2)
// 	layout := "2006-01-02"
// 	t1, err := time.Parse(layout, s1)
// 	if err != nil {
// 		return
// 	}
// 	t2, err := time.Parse(layout, s2)
// 	if err != nil {
// 		return
// 	}
// 	year1 := t1.Year()
// 	year2 := t2.Year()
// 	year_minus := max(year1, year2) - min(year1, year2)
// 	fmt.Printf("%d year ago", year_minus)
// }

// final №1
// func main() {
// 	var s string
// 	var name string
// 	var surname string
// 	var father_name string
// 	var num1 float64
// 	var num2 float64
// 	var num3 float64
// 	fmt.Scan(&s)
// 	fmt.Scan(&name)
// 	fmt.Scan(&surname)
// 	fmt.Scan(&father_name)
// 	fmt.Scan(&num1)
// 	fmt.Scan(&num2)
// 	fmt.Scan(&num3)
// 	layout := "02.01.2006"
// 	data, err := time.Parse(layout, s)
// 	if err != nil {
// 		return
// 	}
// 	data_n := data.AddDate(0, 0, 15)
// 	data_new := data_n.Format(layout)
// 	num_0 := num1 + num2 + num3
// 	total_rub := int(num_0)
// 	total_cop := int((num_0 - float64(total_rub)) * 100 + 0.5)
// 	fmt.Printf("Уважаемый, %s %s %s, доводим до вашего сведения, что бухгалтерия сформировала документы по факту выполненной вами работы.\n", surname, name, father_name)
// 	fmt.Printf("Дата подписания договора: %s. Просим вас подойти в офис в любое удобное для вас время в этот день.\n", data_new)
// 	fmt.Printf("Общая сумма выплат составит %d руб. %d коп.\n", total_rub, total_cop)
// 	fmt.Print("\n")
// 	fmt.Print("С уважением,\nГл. бух. Иванов А.Е.")
// }

// /////////								1 level					///////////////////
// package main

// func main() {
// 	var number int
// 	al := true
// 	fmt.Scanln(&number)

// 	if scale := number * number; scale > 50 {
// 		fmt.Printf("Квадрат числа больше 50: %t", !al)
// 	} else {
// 		fmt.Println("Квадрат числа меньше или равен 50")
// 	}
// }
// как надо делать задачи с условием:
// if num == 5 {
//     // Выполнение кода в случае выполнения условия
//     return // Выход из функции
// }
// Обработка остальных случаев
// №1.1
// func main() {
// 	var s string
// 	fmt.Scanln(&s)
// 	if s == "Go" {
// 		fmt.Println("Go!")
// 		return
// 	}
// 	fmt.Printf("Я знаю только Go!")
// }
// №1.2
// func main() {
// 	var num1 int
// 	var num2 int
// 	fmt.Scanln(&num1, &num2)
// 	if num1 > num2 {
// 		fmt.Println("Первое число больше второго")
// 		return
// 	}
// 	if num1 < num2 {
// 		fmt.Println("Второе число больше первого")
// 		return
// 	}
// 	fmt.Println("Числа равны")
// }
// №1.3
// func main() {
// 	var num1 int
// 	var num2 int
// 	var num3 int
// 	fmt.Scanln(&num1, &num2, &num3)

//		if num := num1 + num2/100; num >= num3 {
//			fmt.Println("Сегодня будет вкусный кофе!")
//			return
//		}
//		fmt.Println("Стоит подкопить")
//	}
//
// №1.4
//
//	func main() {
//		var num1 float64
//		fmt.Scanln(&num1)
//		if num1 > 0 {
//			sqrt := math.Sqrt(num1)
//			fmt.Printf("%.3f", sqrt)
//			return
//		}
//		fmt.Print("-1")
//	}
//
// №1.5
// func main() {
// 	var num int
// 	fmt.Scanln(&num)
// 	if x := math.Abs(float64(num)); x > 0 && x < 10 {
// 		fmt.Println("Число однозначное")
// 		return
// 	}
// 	if num == 0 {
// 		fmt.Println("Число 0")
// 		return
// 	}
// 	if num%2 == 0 {
// 		fmt.Println("Число чётное")
// 		return
// 	}
// 	if num > 0 {
// 		fmt.Println("Число положительное")
// 		return
// 	}
// 	fmt.Println("Число красивое")
// }

// №2.1
// func main() {
// 	var num1, num2, num3 float64
// 	fmt.Scanln(&num1, &num2, &num3)
// 	if num1 == num2 && num1 == num3 && num2 == num3 {
// 		fmt.Println("Максимальное равенство")
// 	} else {
// 		fmt.Println("Не равны")
// 	}
// }

// №2.2
// func main() {
// 	var s1, s2 string
// 	fmt.Scanln(&s1)
// 	fmt.Scanln(&s2)
// 	if len(s1) >= 8 && len(s2) >= 8 {
// 		fmt.Println("Оба пароля надёжные")
// 	} else if len(s1) >= 8 && len(s2) < 8 {
// 		fmt.Println("Только первый пароль надёжный")
// 	} else if len(s1) < 8 && len(s2) >= 8 {
// 		fmt.Println("Только второй пароль надёжный")
// 	} else {
// 		fmt.Printf("Оба пароля ненадёжные")
// 	}
// }

// №2.3
// func main() {
// 	var hod1, hod2 string
// 	fmt.Scanln(&hod1)
// 	fmt.Scanln(&hod2)
// 	switch {
// 	case hod1 == hod2:
// 		fmt.Println("Ничья")
// 	case hod1 == "камень" && hod2 == "ножницы" || hod1 == "ножницы" && hod2 == "бумага" || hod1 == "бумага" && hod2 == "камень":
// 		fmt.Println("Первый игрок победил")
// 	case hod2 == "камень" && hod1 == "ножницы" || hod2 == "ножницы" && hod1 == "бумага" || hod2 == "бумага" && hod1 == "камень":
// 		fmt.Println("Второй игрок победил")
// 	}
// }

// №2.4
// func main() {
// 	var sign string
// 	var temp int
// 	fmt.Scanln(&sign, &temp)
// 	switch {
// 	case sign == "+" && temp > 20:
// 		fmt.Println("Стоит надеть майку и шорты")
// 	case sign == "+" && temp >= 10 && temp <= 20:
// 		fmt.Println("Стоит надеть штаны и кофту")
// 	case sign == "+" && temp <= 9 || sign == "-" && temp <= 5 || temp == 0:
// 		fmt.Println("Стоит надеть куртку")
// 	case sign == "-" && temp > 5:
// 		fmt.Println("Стоит надеть зимнюю куртку")
// 	}
// }
// ЦИКЛ В ЦИКЛЕ
// func main() {
// 	for i := 0; i < 10; i++ {
// 		for j := 0; j < 10; j++ {
// 			if i*j > 20 { // Проверка, что произведение больше 20
// 				continue
// 			}
// 			fmt.Println(i * j)
// 		}
// 	}
// }
// БЕСКОНЕЧНЫЙ ЦИКЛ
// func main() {
// 	for {
// 		var input string
// 		fmt.Scanln(&input)
// 		if input == "exit" { // или нажать ctrl + c
// 			break
// 		}
// 	}
// }
// RANGE
// func main() {
// 	for i := range 10 { // выводит с 0 до 9 включительно
// 		fmt.Println(i)
// 	}
// }
// func main() {
// 	for i, letter := range "Hello, world!" {
// 		fmt.Println(i, string(letter)) // выводится индекс (с нуля) и буква
// 	}
// }
// func main() {
// 	s := "Hello, world!"
// 	for i := 0; i < len(s); i++ {
// 		fmt.Println(i, string(s[i])) // тоже самое только без range в for
// 	}
// }
// func main() {
// 	for _, letter := range "Hello, world!" { // выводится только буква
// 		fmt.Println(string(letter)) // Приведение числа к типу string и вывод в консоли
// 	}
// }

// №3.1.1
// func main() {
// 	for _ = range 5 {
// 		var input string
// 		fmt.Scanln(&input)
// 		if input != "Go" {
// 			fmt.Println("Я знаю только Go!")
// 		} else {
// 			fmt.Println("Go!")
// 		}
// 	}
// }

// №3.1.2
// func main() {
// 	i := 0
// 	for i < 5 {
// 		var input string
// 		fmt.Scanln(&input)
// 		if input == "Go" {
// 			fmt.Println("Go!")
// 		} else {
// 			fmt.Println("Я знаю только Go!")
// 		}
// 		i++
// 	}
// }

// №3.2
// func main() {
// 	var n int
// 	fmt.Scanln(&n)
// 	for _ = range n {
// 		var num float64
// 		fmt.Scanln(&num)
// 		if num <= 100 && num >= 90 {
// 			fmt.Println(5)
// 		} else if num >= 75 && num <= 89 {
// 			fmt.Println(4)
// 		} else if num >= 50 && num <= 74 {
// 			fmt.Println(3)
// 		} else if num <= 49 && num >= 0 {
// 			fmt.Println(2)
// 		} else {
// 			fmt.Println("Неверный балл")
// 		}
// 	}
// }

// №3.3
// func main() {
// 	var n, price_off int
// 	fmt.Scanln(&n)
// 	fmt.Scanln(&price_off)
// 	var s float64
// 	for _ = range n {
// 		var price float64
// 		fmt.Scanln(&price)
// 		s += price - (price * (float64(price_off) / 100))
// 	}
// 	fmt.Println(s)
// }

// №3.4
// func main() {
// 	for {
// 		var str string
// 		fmt.Scanln(&str)
// 		if str == "да" || str == "нет" || str == "чёрный" || str == "белый" {
// 			fmt.Println("Поражение")
// 			break
// 		} else {
// 			fmt.Println("Игра продолжается")
// 		}
// 	}
// }

// №3.5
// import ("fmt", "strings")
// func main() {
// 	var NumOfWords, cnt int
// 	var word string
// 	fmt.Scanln(&NumOfWords)
// 	fmt.Scanln(&word)
// 	for _ = range NumOfWords {
// 		var str string
// 		fmt.Scan(&str)
// 		if str == word || str == strings.ToLower(word) || strings.ToLower(str) == word {
// 			cnt++
// 		}
// 	}
// 	fmt.Println(cnt)
// }

// №3.6
// func main() {
// 	var word string
// 	res := ""
// 	fmt.Scanln(&word)
// 	for _, letter := range word {
// 		if letter == 'а' || letter == 'о' {
// 			continue
// 		}
// 		res += string(letter)
// 	}
// 	fmt.Println(res)
// }

// final №2 done with ai, too hard :(
// func main() {
// 	var queue [5]string
// 	for {
// 		var first, second string
// 		n, _ := fmt.Scanln(&first, &second)
// 		if n == 0 {
// 			continue
// 		}
// 		if n == 1 {
// 			if first == "очередь" {
// 				for i := 0; i < 5; i++ {
// 					name := queue[i]
// 					if name == "" {
// 						name = "-"
// 					}
// 					fmt.Printf("%d. %s\n", i+1, name)
// 				}
// 			} else if first == "количество" {
// 				occ := 0
// 				for i := 0; i < 5; i++ {
// 					if queue[i] != "" {
// 						occ++
// 					}
// 				}
// 				fmt.Printf("Осталось свободных мест: %d\nВсего человек в очереди: %d\n", 5-occ, occ)
// 			} else if first == "конец" {
// 				for i := 0; i < 5; i++ {
// 					name := queue[i]
// 					if name == "" {
// 						name = "-"
// 					}
// 					fmt.Printf("%d. %s\n", i+1, name)
// 				}
// 				break
// 			} else {
// 				fmt.Println("Запись на место номер 0 невозможна: некорректный ввод")
// 			}
// 		} else if n == 2 {
// 			name := first
// 			var place int
// 			parsed, err := fmt.Sscan(second, &place)
// 			occ := 0
// 			for i := range 5 {
// 				if queue[i] != "" {
// 					occ++
// 				}
// 			}
// 			if err != nil || parsed != 1 || place < 1 || place > 5 {
// 				fmt.Printf("Запись на место номер %d невозможна: некорректный ввод\n", place)
// 			} else if occ == 5 {
// 				fmt.Printf("Запись на место номер %d невозможна: очередь переполнена\n", place)
// 			} else if queue[place-1] != "" {
// 				fmt.Printf("Запись на место номер %d невозможна: место уже занято\n", place)
// 			} else {
// 				queue[place-1] = name
// 			}
// 		}
// 	}
// }
/////////////////////////////    level 2    ///////////////////////////////////////////////////
// Задание функции вычисления x вершины параболы
// func findXParabolaVertex(a, b float64) {
// 	x := -b / (2 * a) // Вычисление x вершины параболы
// 	fmt.Print(fmt.Sprintf("x вершина = %.2f", x))
// }

// // Задание функции вычисления y вершины параболы
// func findYParabolaVertex(a, b, c float64) {
// 	discriminant := math.Pow(b, 2) - 4.0 * a * c // Вычисления дискриминанта
// 	y := -discriminant / (4 * a)                 // Вычисление y вершины параболы
// 	fmt.Print(fmt.Sprintf("y вершина = %.2f", y))
// }

// func main() {
// 	findXParabolaVertex(1, -3.0) // a = 1  b = -3.0
// 	fmt.Print("; ")

// 	findYParabolaVertex(1, -3.0, 2) // a = 1  b = -3.0  c = 2
// }

// №1.1
// func GoOrNot(str string) {
// 	if str != "Go" {
// 		fmt.Println("Я знаю только Go!")
// 		return
// 	}
// 	fmt.Println("Go!")
// }
// func main() {
// 	GoOrNot("Go")
// }

// №1.2
// func PrintFlightRow(num, CityA, CityB string, TimeFlight float64, NumReg, gate int, IsGoing bool) {
// 	if IsGoing == false {
// 		fmt.Printf("| %s | %s—%s | %d регистрация продолжается |\n", num, CityA, CityB, NumReg)
// 		return
// 	}
// 	fmt.Printf("| %s | %s—%s | регистрация закончилась, проходите к гейту: %d | длительность полёта %.1f часа |\n", num, CityA, CityB, gate, TimeFlight)
// }

// №1.3
// func printPrice(sum int, TypeOfFood string) {
// 	fmt.Printf("%s будет стоить %d рублей\n", TypeOfFood, sum)
// }
// func BuyFries(size string) {
// 	switch size {
// 	case "S":
// 		printPrice(49, "Картошка фри")
// 	case "M":
// 		printPrice(89, "Картошка фри")
// 	case "L":
// 		printPrice(99, "Картошка фри")
// 	default:
// 		fmt.Println("Некорректный размер")
// 	}
// }
// func BuyCola(size string) {
// 	switch size {
// 	case "S":
// 		printPrice(99, "Кола")
// 	case "M":
// 		printPrice(119, "Кола")
// 	case "L":
// 		printPrice(129, "Кола")
// 	default:
// 		fmt.Println("Некорректный размер")
// 	}
// }
// Функция с возвратом
// func calculateAreaAndPerimeter(length, width float64) (float64, float64) {
// 	area := length * width
// 	perimeter := 2 * (length + width)
// 	return area, perimeter
// }
// func main() {
// 	area, perimeter := calculateAreaAndPerimeter(10.0, 5.0)
// 	fmt.Println("Площадь:", area)
// 	fmt.Println("Периметр:", perimeter)
// }
// Рекурсивная функция
// func factorial(n int) int {
//     if n == 0 {
//         return 1
//     }
//     return n * factorial(n - 1)
// }
// func main() {
//     result := factorial(5)
//     fmt.Println(result)
// }

// №2.1
// func myFunc(a int) int {
// 	a = 1
// 	return a
// }

// func main() {
// 	fmt.Print(myFunc(0))
// }

// №2.2
// func findDiscriminant(a, b, c float64) float64 {
// 	discriminant := math.Pow(b, 2) - 4*a*c
// 	return discriminant
// }

// func SquareRoots(a, b, c float64) (float64, float64) {
// 	// uravnenie : ax2 + bx + c = 0
// 	disc := findDiscriminant(a, b, c)

// 	if disc < 0 {
// 		return 0, 0
// 	} else if disc > 0 {
// 		x1 := ((-b) + math.Sqrt(disc)) / (2 * a)
// 		x2 := ((-b) - math.Sqrt(disc)) / (2 * a)
// 		return math.Max(x1, x2), math.Min(x1, x2)
// 	} else {
// 		x := -b / 2 * a
// 		return x, x
// 	}
// }

// №2.3
// func hasUpper(password string) bool {
// 	for _, r := range password {
// 		if unicode.IsUpper(r) {
// 			return true
// 		}
// 	}
// 	return false
// }
// func hasMinimumLength(password string, num int) bool {
// 	switch {
// 	case len(password) >= num:
// 		return true
// 	default:
// 		return false
// 	}
// }
// func checkPassword(password string) bool {
// 	result1 := hasMinimumLength(password, 8)
// 	result2 := hasUpper(password)
// 	switch {
// 	case result1 == true && result2 == true:
// 		return true
// 	default:
// 		return false
// 	}
// }

// №2.4
//
//	func hasUpper(password string) bool {
//		for _, r := range password {
//			if unicode.IsUpper(r) {
//				return true
//			}
//		}
//		return false
//	}
//
//	func hasMinimumLength(password string, num int) bool {
//		switch {
//		case len(password) >= num:
//			return true
//		default:
//			return false
//		}
//	}
//
//	func hasLowerCase(password string) bool {
//		for _, r := range password {
//			if unicode.IsLower(r) {
//				return true
//			}
//		}
//		return false
//	}
//
//	func ratePassword(password string) string {
//		result1 := hasUpper(password)
//		result2 := hasMinimumLength(password, 8)
//		result3 := hasLowerCase(password)
//		switch {
//		case (result1 == false && result2 == false && result3 == true) || (result1 == false && result2 == true && result3 == false) || (result1 == true && result2 == false && result3 == false):
//			return "Слабый пароль"
//		case (result1 == false && result2 == true && result3 == true) || (result1 == true && result2 == false && result3 == true) || (result1 == true && result2 == true && result3 == false):
//			return "Средний пароль"
//		case (result1 == true && result2 == true && result3 == true):
//			return "Сложный пароль"
//		default:
//			return "Пароль недостаточно безопасен, придумайте новый"
//		}
//	}
//
// Ошибки errors
// var (
// 	ErrDivisionByZero = errors.New("division by zero")
// )
// Функция, которая вторым аргументом возвращает ошибку
// func divide(a, b float64) (float64, error) {
// 	if b == 0 {
// 		// Возврат ошибки вторым значением
// 		return 0, ErrDivisionByZero
// 	}
// 	// Возврат nil вторым значением, если ошибка не произошла
// 	return a / b, nil
// }

// func main() {
// 	result, err := divide(10, 0)
// 	if err != nil { // Проверка, что err не равно nil (в функции divide произошла ошибка)
// 		fmt.Println("Ошибка:", err)
// 		return
// 	}
// 	fmt.Println("Результат:", result)
// }
// Паника panic (использовать в самых крайних случаях, когда нельзя обработать ошибку)
// func main() {
//     fmt.Println("Начало")
//     panic("Что-то пошло не так")
//     fmt.Println("Конец")
// }
// func main() {
//     a, b := 10, 0
//     c := a / b
//     fmt.Println(c)
// }
// Defer(используется в самом конце, но пишется в начале, чтобы не забыть про закрытие файла) и создание файла
// import "os"
// func createFile(filename string, data []byte) error {
//     f, err := os.Create(filename)
//     if err != nil {
//         return err
//     }
//     defer f.Close() // Отложенный вызов функции закрытия файла

//     _, err = f.Write(data)
//     if err != nil {
//         return err
//     }

//	    return nil
//	}
//
// Defer при двойном использовании
//
//	func main() {
//	    defer fmt.Println("World")
//	    defer fmt.Println("Hello")
//	}
//
// Вывод:
// Hello
// World
// Recover - отлов паники
// func main() {
// 	fmt.Println("Start")
// 	defer func() { // Отложенный вызов recover()
// 		if r := recover(); r != nil { // Проверка, что recover() != nil (паника отловлена)
// 			fmt.Println("Recovered from panic:", r)
// 		}
// 	}()

// 	panic("Something went wrong") // Намеренный вызов паники
// 	fmt.Println("End")
// }

// №3.1
// func main() {
// 	var age int
// 	var name string
// 	var passportSeriesAndNumber string

// 	_, err := fmt.Scanln(&age, &name, &passportSeriesAndNumber)
// 	if err != nil {
// 		fmt.Println("Ошибка: некорректный ввод")
// 		return
// 	}
// 	if age < 14 || age > 150 {
// 		fmt.Println("Ошибка: невалидный возраст")
// 		return
// 	}
// 	if len(name) < 2 {
// 		fmt.Println("Ошибка: невалидное имя")
// 		return
// 	}
// 	if len(passportSeriesAndNumber) != 10 {
// 		fmt.Println("Ошибка: невалидная серия и номер паспорта")
// 		return
// 	}
// 	fmt.Println(fmt.Sprintf("Имя: %s. Возраст: %d. Серия и номер паспорта: %s", name, age, passportSeriesAndNumber))
// }

// №3.2
// var (
// 	DivisionByZeroError = errors.New("division by zero is not allowed")
// )

// func Divide(a, b int) (float64, error) {
// 	if b == 0 {
// 		return 0, DivisionByZeroError
// 	}
// 	return (float64(a) / float64(b)), nil
// }

// №3.3
// var (
// 	isAmmountCorrect           = errors.New("amount is incorrect")
// 	isAmmountBiggerThanBalance = errors.New("amount bigger than balance")
// 	isBalanceCorrect           = errors.New("balance is incorrect")
// )
// var Balance float64 = 0
// func topUpBalance(amount float64) error {
// 	if amount <= 0 {
// 		return isAmmountCorrect
// 	}
// 	Balance += amount
// 	return nil
// }
// func TopUpAndGetBalance(amount float64) (float64, error) {
// 	err := topUpBalance(amount)
// 	if Balance <= 0 {
// 		return 0, isBalanceCorrect
// 	}
// 	if err != nil {
// 		return 0, isAmmountCorrect
// 	}
// 	return Balance, nil
// }
// func chargeFromBalance(amount float64) error {
// 	if amount <= 0 {
// 		return isAmmountCorrect
// 	}
// 	if amount > Balance {
// 		return isAmmountBiggerThanBalance
// 	}
// 	Balance -= amount
// 	return nil
// }
// func ChargeFromAndGetBalance(amount float64) (float64, error) {
// 	err := chargeFromBalance(amount)
// 	if Balance <= 0 {
// 		return 0, isBalanceCorrect
// 	}
// 	if err != nil {
// 		return 0, isAmmountCorrect
// 	}
// 	return Balance, nil
// }

// №3.4
// func CheckLetters(text string) string {
// 	cnt := strings.Count(text, "е")
// 	if cnt <= 0 {
// 		return fmt.Sprintln("Текст готов к публикации!")
// 	}
// 	return fmt.Sprintf("Количество возможных ошибок: %d, перепроверьте текст", cnt)
// }

// №3.5
// func PrintComplexNumber(z complex64) {
// 	real := real(z)
// 	notreal := imag(z)
// 	fmt.Printf("Действительная часть: %.2f. Мнимая часть: %.2f", real, notreal)
// }
// func main() {
// 	PrintComplexNumber(complex(-1, -10))
// }

// final №3
// import "unicode/utf8", "time"
// var (
// 	error1 = errors.New("исправь свой ответ, а лучше ложись поспать")
// )
// var (
// 	now = TimeNow()
// )
// func currentDayOfTheWeek() string{
// 	day := now.Weekday()
// 	switch day.String(){
// 	case "Monday":
// 		return "Понедельник"
// 	case "Tuesday":
// 		return "Вторник"
// 	case "Wednesday":
// 		return "Среда"
// 	case "Thursday":
// 		return "Четверг"
// 	case "Friday":
// 		return "Пятница"
// 	case "Sunday":
// 		return "Суббота"
// 	default:
// 		return "Воскресенье"
// 	}
// }
// func dayOrNight() string{
// 	hours := now.Hour()
// 	StartOfDay := 10
// 	EndOfDay := 22
// 	if hours < StartOfDay || hours > EndOfDay{
// 		return "Ночь"
// 	}
// 	return "День"
// }
// func nextFriday() int{
// 	day := int(now.Weekday())
// 	CntToFriday := (5 - day + 7) % 7
// 	return CntToFriday
// }
// func CheckCurrentDayOfTheWeek(answer string) bool{
// 	if strings.ToLower(answer) == strings.ToLower(currentDayOfTheWeek()){
// 		return true
// 	}
// 	return false
// }
// func CheckNowDayOrNight(answer string) (bool, error){
// 	if utf8.RuneCountInString(answer) != 4{
// 		return false, error1
// 	}
// 	if strings.ToLower(answer) == strings.ToLower(dayOrNight()){
// 		return true, nil
// 	}
// 	return false, nil
// }

//////////////////////////////////////////    level 3   //////////////////////////////////////////////////////////

// конкатенация (от 2 и более строк):
// name := "hello"
// world := "world"
// conc := name + "," + world

// интерполяция (лучше чем конкатенация):
// name := "hello"
// world := "world!"
// newName := fmt.Sprintf("%s, %s", name, world) // Производим интерполяцию строк
// newLength := len(newName)
// fmt.Println(newLength)  // Output: 13
// fmt.Println(newName)

// руны
// name := "異體字"
// firstLetter := []rune(name)[0] // конвертируем строку в упорядоченный набор рун
// //  И с помощью [0] забираем первый элемент
// fmt.Println(firstLetter) // Вывод: 30064
// fmt.Println(string(firstLetter)) // Вывод: 異

// strings.join
// func main() {
//     words := []string{"Это", "несколько", "слов"}
//     joined := strings.Join(words, " ")
//     fmt.Println(joined) // Вывод: Это несколько слов
// }

// strings.replace
// func main() {
//     text := "Я ЛЮБЛЮ Golang"
//     fmt.Println(strings.Replace(text, "Golang", "GO", -1)) // Заменяем все вхождения подстроки Golang на GO
//     // Вывод: Я ЛЮБЛЮ GO
// }

// №1.1
// func CountLengthAndBytes(first, second string) string {
// 	words := []string{first, second}
// 	joined := strings.Join(words, "")
// 	SumOfBites := len(joined)
// 	SumOfRunes := utf8.RuneCountInString(joined)
// 	return fmt.Sprintf("Объединённая строка: %s. Количество байт: %d. Количество символов: %d.", joined, SumOfBites, SumOfRunes)
// }

// №1.2
// func CheckOnlyASCII(s string) bool {
// 	MaxNumOfBites := unicode.MaxASCII
// 	for _, r := range s { // возвращает _ - индекс и r - руну
// 		if r > MaxNumOfBites {
// 			return false
// 		}
// 	}
// 	return true
// }

// №1.3
// func NumbersToLetters(input string) string {
// 1 способ
// Nums := []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "+", "-", "*", "/"}
// NumsAndSymbols := []string{"ноль", "один", "два", "три", "четыре", "пять", "шесть", "семь", "восемь", "девять", "плюс", "минус", "умножить на", "разделить на"}
// for i := range NumsAndSymbols {
// 	input = strings.ReplaceAll(input, Nums[i], NumsAndSymbols[i])
// 	continue
// }
// return input
// 2 способ (более нажедный)
// replaced := strings.NewReplacer(
// 	"0", "ноль",
// 	"1", "один",
// 	"2", "два",
// 	"3", "три",
// 	"4", "четыре",
// 	"5", "пять",
// 	"6", "шесть",
// 	"7", "семь",
// 	"8", "восемь",
// 	"9", "девять",
// 	"+", "плюс",
// 	"-", "минус",
// 	"*", "умножить на",
// 	"/", "разделить на",
// )
// return replaced.Replace(input)
// }

// Массивы
// var numbers [5]int код, который создает массив на пять целых чисел
// var fruits [3]string = [3]string{"apple", "banana", "orange"} - присваивание начальных значений
// var fruits = [...]string{"apple", "banana", "orange"} - присваивание значений, которое подстраивается под кол-во введенных значений

// №2.1
// func FiveSteps(array [5]int) [5]int {
// 	var reversed [5]int
// 	for i := len(array) - 1; i >= 0; i-- {
// 		reversed[4-i] = array[i]
// 	}
// 	return reversed
// }

// №2.2
// func ThirdElementInArray(array [6]int) int {
// 	return array[2]
// }

// №2.3
// func FindMaxMinInArray(array [10]int) (int, int) {
// 	max_num := array[0]
// 	min_num := array[0]
// 	for _, r := range array {
// 		if max_num < r {
// 			max_num = r
// 		}
// 		if min_num > r {
// 			min_num = r
// 		}
// 	}
// 	return max_num, min_num
// }

// №2.4
// func SumOfArray(array [6]int) int {
// 	sum := 0
// 	for _, r := range array {
// 		sum += r
// 	}
// 	return sum
// }

// №2.5
// func PrettyArrayOutput(array [9]string) {
// 	for i, r := range array {
// 		switch {
// 		case i+1 > 0 && i+1 <= 7:
// 			fmt.Printf("%d я уже сделал: %s\n", i+1, r)
// 		default:
// 			fmt.Printf("%d не успел сделать: %s\n", i+1, r)
// 		}
// 	}
// }

// Слайсы
// type slice struct {
// 	array unsafe.Pointer // Указатель на элемент массива, с которого начинается слайс
// 	len   int            // Длина
// 	cap   int            // Ёмкость
// }
//Объявление слайса
// a := [5]int{0, 1, 1, 2, 3} // Объявляем массив a из пяти элементов
// b := a[:]                  // [0 1 1 2 3]
// c := a[2:]                 // [1 2 3]
// d := a[:3]                 // [0 1 1]
// e := a[1:3]                // [1 1]
// Создание слайсов
// a := make([]int, 2) // Создаём слайс целых чисел длиной 2
// a[0] = 0
// a[1] = 1
// fmt.Println(a) // [0 1]
// Длина и емкость
// a := []int{0, 1, 1, 2, 3}
// fmt.Println(len(a), cap(a)) // 5 длина , 5 емкость
// b := a[:3] // [0, 1, 1]
// fmt.Println(len(b), cap(b)) // 3 длина , 5 емкость
// Переполнение
// a := make([]int, 2, 3)
// fmt.Println(len(a), cap(a)) // 2, 3
// a[0], a[1] = 0, 1
// b := append(a, 1) // Ёмкость a больше длины, копирования не происходит
// c := append(b, 2) // Ёмкость b равна длине, поэтому, чтобы увеличить массив, создаётся копия c [0] = 0
// b[0] = 42 // Значение изменится, только в слайсах a и b
// fmt.Println(a) // [42 1]
// fmt.Println(b) // [42 1 1]
// fmt.Println(c) // [0 1 1 2]
// Сортировка
// intSlice := []int{4, 5, 2, 1, 3, 9, 7, 8, 6}
// fmt.Println(sort.IntsAreSorted(intSlice)) // Проверим, отсортирован ли слайс
// sort.Ints(intSlice)	// Сама сортировка
// fmt.Println(intSlice) // [1 2 3 4 5 6 7 8 9]
// stringSlice := []string{"Go", "Bravo", "Gopher", "YaLyceum", "Alpha", "Grin", "Delta"}
// sort.Strings(stringSlice) // Сортировка уже для строк
// fmt.Println(stringSlice) // [Alpha Bravo Delta Go Gopher Grin YaLyceum]

// №3.1
// func SliceCopy(nums []int) []int {
// 	if nums == nil {
// 		return nil
// 	}
// 	NewSlice := make([]int, 0, len(nums))
// 	for _, r := range nums {
// 		NewSlice = append(NewSlice, r)
// 	}
// 	return NewSlice
// }

// №3.2
// func Join(nums1, nums2 []int) []int {
// 	if nums1 == nil && nums2 == nil {
// 		return nil
// 	}
// 	NewSlice := make([]int, len(nums1)+len(nums2))
// 	copy(NewSlice, nums1)
// 	copy(NewSlice[len(nums1):], nums2)
// 	return NewSlice
// }

// №3.3
// func Mix(nums []int) []int {
// 	newSlice := make([]int, 0, len(nums))
// 	half := len(nums) / 2
// 	1 способ
// 	firstHalf := nums[:half]
// 	secondHalf := nums[half:]
// 	for i := range half {
// 		newSlice = append(newSlice, firsHalf[i])
// 		newSlice = append(newSlice, secondHalf[i])
// 	}
// 	2 способ
// 	for i := range half {
// 		newSlice = append(newSlice, nums[i])
// 		newSlice = append(newSlice, nums[i+half])
// 	}
// 	return newSlice
// }

// №3.4
// var (
// 	errZeroOrLess = errors.New("ошибка")
// )

// func UnderLimit(nums []int, limit int, n int) ([]int, error) {
// 	if nums == nil || limit < 0 || n < 0 {
// 		return nil, errZeroOrLess
// 	}
// 	sliceLimit := make([]int, 0, n)
// 	for _, v := range nums {
// 		if v < limit && len(sliceLimit) < n {
// 			sliceLimit = append(sliceLimit, v)
// 		} else {
// 			break
// 		}
// 	}
// 	return sliceLimit, nil
// }

// Хэш-таблица, хэш-код, map
// m := make(map[string]int)
// res := m[key] // Получим значение
// res, ok := m[key] // Получим значение, а в переменную ok — булевый ответ, есть ли такой ключ в массиве
// func main() {
// 	var marks = map[string]int{"Arseniy": 4, "Polina": 5}
// 	fmt.Println(marks) // map[Arseniy:4 Polina:5]
// 	delete(marks, "Arseniy")
// 	fmt.Println(marks) // map[Polina:5]
// }
// func containsDuplicate(nums []int) bool {
//     set := make(map[int]bool)
//     for _, num := range nums {
//         if _, ok := set[num]; ok { // Если такой ключ уже есть, переходим к return
//             return true
//         }
//         set[num] = true
//     }
//     return false
// }
// func countOccurrences(nums []int) map[int]int {
// 	occurrences := make(map[int]int)
// 	for _, num := range nums {
// 		occurrences[num]++
// 	}
// 	return occurrences
// }
// func main() {
// 	numbers := []int{1, 2, 3, 2, 1, 3, 4, 5, 4, 1}
// 	result := countOccurrences(numbers)
// 	fmt.Println("Результат подсчёта повторений:")
// 	for num, count := range result {
// 		fmt.Printf("%d встречается %d раз(а)\n", num, count)
// 	}
// }
// Мемоизация на примере чисел фибоначчи
// var memo = map[int]int{}
// func fib(n int) int {
//     if n < 2 {
//         return n
//     }
//     if val, ok := memo[n]; ok {
//         return val
//     }
//     memo[n] = fib(n-1) + fib(n-2)
// 	   return memo[n] // функция будет искать значение в словаре memo и возвращать его, если оно уже было вычислено
// }

// №4.1
// func FindMaxKey(m map[int]int) int {
// 	maxKey := 0
// 	ifFirst := true
// 	for num := range m {
// 		if ifFirst || num > maxKey {
// 			maxKey = num
// 			ifFirst = false
// 		}
// 	}
// 	return maxKey
// }

// №4.2
// func SumOfValuesInMap(m map[int]int) int {
// 	sum := 0
// 	for _, val := range m {
// 		sum += val
// 	}
// 	return sum
// }

// №4.3
// func SwapKeysAndValues(m map[string]string) map[string]string {
// 	m1 := make(map[string]string, len(m))
// 	for k, v := range m {
// 		m1[v] = k
// 	}
// 	return m1
// }

// №4.4
// func CountingSort(contacts []string) map[string]int {
// 	result := make(map[string]int)
// 	for _, r := range contacts {
// 		result[r]++
// 	}
// 	return result
// }

// №4.5
// func DeleteLongKeys(m map[string]int) map[string]int {
// newMap := make(map[string]int) // 1 способ
// for k, v := range m {
// 	if utf8.RuneCountInString(k) < 6 {
// 		continue
// 	}
// 	newMap[k] = v
// }
// return newMap
// 	for k := range m { // 2 способ
// 		if utf8.RuneCountInString(k) < 6 {
// 			delete(m, k)
// 		}
// 	}
// 	return m
// }

// final 4
// func getTopWords(wordMap map[string]int, n int) []string {
// 	key := make([]string, 0, len(wordMap))
// 	for word := range wordMap {
// 		key = append(key, word)
// 	}
// 	sort.Slice(key, func(i, j int) bool {
// 		return wordMap[key[i]] > wordMap[key[j]]
// 	})
// 	if n > len(key) {
// 		return key
// 	}
// 	return key[:n]
// }
// func AnalyzeText(text string) {
// 	text = strings.ToLower(text)
// 	text = strings.ReplaceAll(text, "!", " ")
// 	text = strings.ReplaceAll(text, "?", " ")
// 	text = strings.ReplaceAll(text, ".", " ")
// 	text = strings.ReplaceAll(text, ",", " ")
// 	deleteWords := strings.Fields(text)
// 	cntWords := len(deleteWords)
// 	Words := make(map[string]int)
// 	for _, word := range deleteWords {
// 		Words[word]++
// 	}
// 	cntUniqeWord := len(Words)
// 	theTop := getTopWords(Words, 5)
// 	fmt.Printf("Количество слов: %d\n", cntWords)
// 	fmt.Printf("Количество уникальных слов: %d\n", cntUniqeWord)
// 	fmt.Printf("Самое часто встречающееся слово: %q (встречается %d раз)\n", theTop[0], Words[theTop[0]])
// 	fmt.Print("Топ-5 самых часто встречающихся слов:\n")
// 	for _, v := range theTop {
// 		fmt.Printf("%q: %d раз\n", v, Words[v])
// 	}
// }

///////////////////////////////////////////     level 4     ////////////////////////////////////////////////////////////
// Структуры
// type Student struct {
//     name string
//     age  int
// }
// func main() {
//     student1 := Student{name: "vasya", age: 15}
// }
// Методы
// func (s Student) printData() { // по значению
//     fmt.Printf("Name: %s, Age: %d\n", s.Name, s.Age)
// }
// student1 := Student{Name: "vasya", Age: 15}
// student1.printData()
// func (s *Student) printData() { // с указателем
//     fmt.Printf("Name: %s, Age: %d\n", s.Name, s.Age)
// }
// type Rectangle struct {
//     width  float64
//     height float64
// }
// func (r Rectangle) Area() float64 { // площадь треугольника
//     return r.width * r.height
// }
// func (r Rectangle) Scale(factor float64) (float64, float64) { // изменяет размер в factor раз
//     r.width *= factor
//     r.height *= factor
//     return r.width, r.height
// }
// rect := Rectangle{width: 10, height: 5}
// area := rect.Area()
// scaledW, scaledH := rect.Scale(2.0)

// №1.1
// type Person struct {
// 	name    string
// 	age     int
// 	address string
// }
// func (p Person) PrettyPrint() {
// 	fmt.Printf("Name: %s\n", p.name)
// 	fmt.Printf("Age: %d\n", p.age)
// 	fmt.Printf("Address: %s\n", p.address)
// }

// №1.2
// type Employee struct {
// 	name     string
// 	position string
// 	salary   float64
// 	bonus    float64
// }
// func (e Employee) CalculateTotalSalary() {
// 	fmt.Printf("Employee: %s\n", e.name)
// 	fmt.Printf("Position: %s\n", e.position)
// 	fmt.Printf("Total Salary: %.2f\n", e.salary+e.bonus)
// }

// №1.3
// type Student struct {
// 	name            string
// 	solvedProblems  int
// 	scoreForOneTask float64
// 	passingScore    float64
// }
// func (s Student) IsExcellentStudent() bool {
// 	if float64(s.solvedProblems)*s.scoreForOneTask >= s.passingScore {
// 		return true
// 	}
// 	return false
// }

// Интерфейс
// type MyInterface interface {
//     Method1(arg1 type1, arg2 type2) returnType1
//     Method2(arg1 type1) returnType2
//     ...
// }
// type Person struct {
//     Name string
//     Age  int
// }
// type Human interface {
//     SayHello()
// }
// func (p Person) SayHello() {
//     fmt.Printf("Hello, my name is %s and I'm %d years old.\n", p.Name, p.Age)
// }
// var h Human = Person{Name: "John", Age: 25}
// h.SayHello()
// type Shape interface {
//     Area() float64
// }
// func CalculateArea(s Shape) float64 {
//     return s.Area()
// }
// func SomeFunction(arg interface{}) { // пустой интерфейс
//     // ...
// }
// value, ok := x.(T) // T — какой-то тип, здесь неважно, какой
// var x interface{} = "hello"
// s, ok := x.(string)
// if ok {
//     fmt.Println(s)
// } else {
//     fmt.Println("not a string")
// }

// №2.1
// type Shape interface {
// 	Area() float64
// }
// type Circle struct {
// 	radius float64
// }
// type Rectangle struct {
// 	width  float64
// 	height float64
// }
// func (r Rectangle) Area() float64 {
// 	return r.height * r.width
// }
// func (c Circle) Area() float64 {
// 	return math.Pi * c.radius * c.radius
// }

// №2.2
// type Animal interface {
// 	MakeSound() string
// }
// type Dog struct{}
// type Cat struct{}

// func (d Dog) MakeSound() {
// 	fmt.Println("Гав!")
// }
// func (c Cat) MakeSound() {
// 	fmt.Println("Мяу!")
// }

// №2.3
// type Logger interface {
// 	Log(message string)
// }
// type LogLevel string

// const (
// 	Error LogLevel = "Error"
// 	Info  LogLevel = "Info"
// )

// type Log struct {
// 	Level LogLevel
// }

// func (l Log) Log(message string) {
// 	switch l.Level {
// 	case Error:
// 		fmt.Printf("ERROR: %s\n", message)
// 	case Info:
// 		fmt.Printf("INFO: %s\n", message)
// 	}
// }
// func main() {
// 	infoLog := &Log{Level: Info}
// 	infoLog.Log("This is an info message")
// }

// ООП (очень схоже с структурой)
// type Cat struct {
//     Name string
// }
// // Конструктор. Функция, которая создаёт экземпляр нашего объекта
// func NewCat(name string) Cat {
//     return Cat{Name: name}
// }
// // Метод Meow() — то есть «мяукать»
// func (c Cat) Meow() {
//     fmt.Printf("%s мяукнул(а)!\n", c.Name)
// }
// func main() {
//     myCat := NewCat("Барсик")
//     myCat.Meow()
// }
// Конструктор
// type Person struct {
// 	Name       string
// 	MiddleName string
// 	Age        int
// }
// // Конструктор в Go обычно возвращает новый экземпляр структуры
// func NewPerson(name, middleName string) (*Person, error) {
// 	if name == "" {
// 		return nil, fmt.Errorf("имя не может быть пустым")
// 	}
// 	if middleName == "" {
// 		middleName = "Отчество отсутствует"
// 	}
// 	return &Person{Name: name, MiddleName: middleName, Age: 40}, nil
// }
// func main() {
// 	// Используем конструктор
// 	person, err := NewPerson("Alice", "")
// 	if err != nil {
// 		panic(err)
// 	}
// 	fmt.Printf("Имя: %s, Возраст: %d\n", person.Name, person.Age)
// }
// Агрегация (внутренний объект не абсолютно зависим от внешнего)
// type Engine struct {
//     Model string
// }
// type Car struct {
//     Make   string
//     Engine Engine
// }
// func main() {
//     engine := Engine{Model: "V6"}
//     car := Car{Make: "Toyota", Engine: engine}

//     fmt.Printf("Car Make: %s\n", car.Make)
//     fmt.Printf("Engine Model: %s\n", car.Engine.Model)
// }
// Композиция (один объект - часть другого и не может существовать сам по себе)
// type Engine struct {
//     Model string
// }
// type Car struct {
//     Make string
//     Engine // Встраивание структуры
// }
// func main() {
//     car := Car{Make: "Ford", Engine: Engine{Model: "V8"}}
//     fmt.Printf("Car Make: %s\n", car.Make)
//     fmt.Printf("Engine Model: %s\n", car.Model) // Мы можем обращаться к Engine как к полю Car
// }

// №3.1
// type Book struct {
// 	Title  string
// 	Author string
// 	Year   int
// 	Genre  string
// }
// func NewBook(title, author string, year int, genre string) *Book {
// 	return &Book{Title: title, Author: author, Year: year, Genre: genre}
// }

// №3.2
// type User struct {
// 	Name     string
// 	Age      int
// 	IsActive bool
// }
// func NewUser(name string, age int) (*User, error) {
// 	if name == "" {
// 		return nil, fmt.Errorf("name is empty for user")
// 	}
// 	if age == 0 {
// 		age = 18
// 	}
// 	return &User{Name: name, Age: age, IsActive: true}, nil
// }

// №3.3
// type User struct {
// 	ID    int
// 	Name  string
// 	Email string
// 	Age   int
// }
// type Report struct {
// 	User
// 	ReportID int
// 	Date     string
// }
// func CreateReport(user User, reportDate string) Report {
// 	reportID := user.ID + user.Age
// 	return Report{User: user, ReportID: reportID, Date: reportDate}
// }
// func GenerateUserReports(users []User, reportDate string) []Report {
// 	report := make([]Report, 0, len(users))
// 	for _, v := range users {
// 		report = append(report, CreateReport(v, reportDate))
// 	}
// 	return report
// }

// Полиморфизм
// type Animal interface {
//     Speak() string
// }
// type Dog struct {
//     Name string
// }
// func (d *Dog) Speak() string {
//     return "Woof!"
// }
// type Cat struct {
//     Name string
// }
// func (c *Cat) Speak() string {
//     return "Meow!"
// }
// type Cow struct {
//     Name string
// }
// func (c *Cow) Speak() string {
//     return "Moo!"
// }
// func main() {
//     animals := []Animal{
//         &Dog{"Fido"},
//         &Cat{"Fluffy"},
//         &Cow{"Betsy"},
//     }
//     for _, animal := range animals {
//         fmt.Println(animal.Speak())
//     }
// }

// Композиция элементов
// Интерфейс Reader
// type Reader interface {
//     Read() string
// }
// // Интерфейс Writer
// type Writer interface {
//     Write(data string)
// }
// // Интерфейс ReadWriter объединяет методы Reader и Writer
// type ReadWriter interface {
//     Reader
//     Writer
// }
// // Структура, которая реализует интерфейс ReadWriter
// type TextProcessor struct {
//     data string
// }
// func (tp *TextProcessor) Read() string {
//     return tp.data
// }
// func (tp *TextProcessor) Write(data string) {
//     tp.data = data
// }
// func main() {
//     tp := &TextProcessor{}
//     // Используем интерфейс ReadWriter
//     var rw ReadWriter = tp
//     rw.Write("Hello, World!")
//     fmt.Println(rw.Read()) // Вывод: Hello, World!
// }

// №4.1
// type Vehicle interface {
// 	CalculateTravelTime(distance float64) float64
// }
// type Car struct {
// 	Type     string
// 	Speed    float64
// 	FuelType string
// }
// type Motorcycle struct {
// 	Type     string
// 	Speed    float64
// 	FuelType string
// }
// func (c Car) CalculateTravelTime(distance float64) float64 {
// 	return distance / c.Speed
// }
// func (m Motorcycle) CalculateTravelTime(distance float64) float64 {
// 	return distance / m.Speed
// }
// func EstimateTravelTime(vehicles []Vehicle, distance float64) map[string]float64 {
// 	m := make(map[string]float64)
// 	for _, v := range vehicles {
// 		key := reflect.TypeOf(v).String()
// 		m[key] = v.CalculateTravelTime(distance)
// 	}
// 	return m
// }

// №4.2
// type Writer interface {
// 	Write(p []byte) int
// }
// type Reader interface {
// 	Read() []byte
// }
// type ReaderWriter interface {
// 	Writer
// 	Reader
// }
// type UpperReaderWriter struct {
// 	UpperString string
// }
// func (up *UpperReaderWriter) Write(p []byte) int {
// 	up.UpperString = strings.ToUpper(string(p))
// 	return len(string(p))
// }
// func (up UpperReaderWriter) Read() []byte {
// 	return []byte(up.UpperString)
// }

// Если с заглавной буквы, то экспортируемое, а если с строчной, то неэкспортируемое

// import (
// 	"fmt"
// 	"students"
// )
// func main() {
// 	student := students.User{Gender: "Male", Name: "ALex"}
// 	fmt.Print(student)
// }
// Модификаторы доступа (приватное и публичное поля)
// type MyStruct struct {
//     myField int // Приватное поле
// 	MyFiled int // Публичное поле
// }
// func (s *MyStruct) MyMethod() {
//     // Этот метод может получить доступ к myField,
//     // потому что они находятся в том же пакете
//     s.myField = 42
// }
// Инкапсуляция
// type Circle struct {
//     radius float64
// }
// func (c *Circle) Area() float64 {
//     return math.Pi * c.radius * c.radius
// }
// func NewCircle(radius float64) *Circle {
//     return &Circle{radius: radius}
// }
// func main() {
//     c := NewCircle(5)
//     fmt.Println(c.Area())
// }

// №5.1
// var (
// 	LowerZeroBalance = errors.New("баланс меньше нуля")
// )
// type Account struct {
// 	balance float64
// 	owner   string
// }
// func NewAccount(owner string) *Account {
// 	return &Account{owner: owner, balance: 0}
// }
// func (a *Account) SetBalance(value float64) error {
// 	if value <= 0 {
// 		return LowerZeroBalance
// 	}
// 	a.balance = value
// 	return nil
// }
// func (a *Account) GetBalance() float64 {
// 	return a.balance
// }
// func (a *Account) Deposit(value float64) error {
// 	if value <= 0 {
// 		return LowerZeroBalance
// 	}
// 	a.balance += value
// 	return nil
// }
// func (a *Account) Withdraw(value float64) error {
// 	if value <= 0 {
// 		return LowerZeroBalance
// 	}
// 	if value > a.balance {
// 		return fmt.Errorf("недостаточно средств")
// 	}
// 	a.balance -= value
// 	return nil
// }

// №5.2
// package config
// type Config struct{
// 	DefaultBalance float64
// }
// func NewConfig() *Config{
// 	return &Config{DefaultBalance: 1000}
// }

// final 4
// type Animal interface {
// 	MakeSound() string
// 	GetName() string
// 	GetInfo() string
// }
// type animal struct {
// 	name    string
// 	species string
// 	age     int
// 	sound   string
// }
// func (a animal) MakeSound() string {
// 	return a.sound
// }
// func (a animal) GetName() string {
// 	return a.name
// }
// func (a animal) GetInfo() string {
// 	return fmt.Sprintf("Имя: %s, Вид: %s, Возраст: %d", a.name, a.species, a.age)
// }
// func NewAnimal(name, species string, age int, sound string) Animal {
// 	return &animal{name: name, species: species, age: age, sound: sound}
// }
// func ZooShow(animals []Animal) {
// 	for _, val := range animals {
// 		fmt.Println(val.GetInfo())
// 		fmt.Println(val.MakeSound())
// 	}
// }
// type ZooKeeper struct{}
// func (z ZooKeeper) Feed(animal Animal) {
// 	fmt.Printf("Смотритель зоопарка кормит %s. %s!\n", animal.GetName(), animal.MakeSound())
// }

//////////////////////////////////////////////// level 5 ///////////////////////////////////////////////////////

// Тесты
// func TestSomething(t *testing.T) {
//     // ...
// }
// func TestConcurrentFunctionality(t *testing.T) {
//     t.Run("Increment", testIncrement)
//     t.Run("Decrement", testDecrement)
// }
// func testIncrement(t *testing.T) {
//     // тело теста инкрементации...
// }
// func testDecrement(t *testing.T) {
//     // тело теста декрементации...
// }

// Пример кода на тест
// 1 файл
// package printer
// import "fmt"
// func PrintHello(name string) string {
//     return fmt.Sprintf("Hello, %s!", name)
// }
// 2 файл
// package printer
// import "testing"
// func TestPrintHello(t *testing.T) {
//     got := PrintHello("Igor")
//     expected := "Hello, Igor!"

//     if got != expected {
//     t.Fatalf(`PrintHello("Igor") = %q, want %q`, got, expected)
//     }
// }
// go test чтобы запустить тест
// go test -v позволяет увидеть подробную инфу
// $ go test кэшированный результат (т.е от какого-то момента)
// go clean -cache удаляет кэш и временные файлы
// go test -v -count=3 выполняет тест определенное кол-во раз(в данном случае 3 раза)
// go test -run=... для запуска отдельных тестов
// go test -v ./... запускает тест во всех пакетах внутри текущего модуля
// go test -cover на сколько процентов задействован пакет или функция

// Table driven testing
// func TestSum(t *testing.T) {
//         // набор тестов
//         cases := []struct {
//             // имя теста
//             name string
//             // значения на вход тестируемой функции
//             values []int
//             // желаемый результат
//             want int
//         }{
//             // тестовые данные № 1
//             {
//                 name: "positive values",
//                 values: []int{1, 2, 3},
//                 want: 6,
//             },
//             // тестовые данные № 2
//             {
//                 name: "mixed values",
//                 values: []int{-1, 2, -3},
//                 want: -2,
//             },
//         }
//         // перебор всех тестов
//         for _, tc := range cases {
//             tc := tc
//             // запуск отдельного теста
//             t.Run(tc.name, func(t *testing.T) {
//                 // тестируем функцию Sum
//                 got := Sum(tc.values...)
//                 // проверим полученное значение
//                 if got != tc.want {
//                         t.Errorf("Sum(%v) = %v; want %v", tc.values, got, tc.want)
//                 }
//             })
//         }
// }

// №1.1
// func Sum(a, b int) int {
// 	return a + b
// }
// func TestSUm(t *testing.T) {
// 	a := 10
// 	b := 5
// 	got := Sum(a, b)
// 	expected := 15
// 	if got != expected {
// 		t.Fatalf("Sum(%d, %d) got: %d, want: %d", a, b, got, expected)
// 	}
// }

// №1.2
// import "testing"
// type Test struct {
// 	in  int
// 	out string
// }
// var tests = []Test{
// 	{-1, "negative"},
// 	{5, "short"},
// 	{0, "zero"},
// 	{67, "long"},
// 	{200, "very long"},
// }
// func TestLength(t *testing.T) {
// 	for i, test := range tests {
// 		size := Length(test.in)
// 		if size != test.out {
// 			t.Errorf("#%d: Size(%d)=%s; want %s", i, test.in, size, test.out)
// 		}
// 	}
// }

// №1.3
// func TestMultiply(t *testing.T) {
// 	a := 50
// 	b := -67
// 	got := Multiply(a, b)
// 	expected := a * b
// 	if got != expected {
// 		t.Fatalf("Multiply(%d, %d) got: %d, expected: %d", a, b, got, expected)
// 	}
// }

// №1.4
// func TestDeleteVowels(t *testing.T){
// 	values := []struct{
// 		str string
// 		want string
// 	}{
// 		{
// 			str: "Yandexyandex",
// 			want: "Yndxyndx",
// 		},
// 		{
// 			str: "",
// 			want: "",
// 		},
// 		{
// 			str: "Ya lubly vseh, vsem mira i dobra. FUCK YOU!",
// 			want: "Y lbly vsh, vsm mr dbr. FCK Y!",
// 		},
//         {
//             str: "aiuoeyI",
//             want: "y",
//         },
//         {
//             str: "a, o, i, u, u, e, a",
//             want: ", , , , , , ",
//         },
// 	}
// 	for _, tc := range values{
// 		tc := tc
// 		t.Run(tc.str, func(t *testing.T){
// 			got := DeleteVowels(tc.str)
// 			if got != tc.want{
// 				t.Errorf("DeleteVowels(%s) got: %s, want: %s", tc.str, got, tc.want)
// 			}
// 		})
// 	}
// }

// №1.5
// func TestGetUTFLength(t *testing.T) {
// 	cases := []struct {
// 		in      []byte
// 		want    int
// 		wantErr error
// 	}{
// 		{
// 			in:      []byte{0xff, 0xfe, 0xfd},
// 			want:    0,
// 			wantErr: ErrInvalidUTF8,
// 		},
// 		{
// 			in:      []byte("hello, привет, bonjur"),
// 			want:    21,
// 			wantErr: nil,
// 		},
// 		{
// 			in:      []byte("世界世界世界"),
// 			want:    18,
// 			wantErr: nil,
// 		},
// 		{
// 			in:      []byte(""),
// 			want:    0,
// 			wantErr: nil,
// 		},
// 	}
// 	for _, tc := range cases {
// 		tc := tc
// 		t.Run(string(tc.in), func(t *testing.T) {
// 			got, gotErr := GetUTFLength(tc.in)
// 			if got != tc.want || !errors.Is(gotErr, tc.wantErr) {
// 				t.Errorf("GetUTFLength(%s), got: %d, got error: %v, want: %d, want error: %v", tc.in, got, gotErr, tc.want, tc.wantErr)
// 			}
// 		})
// 	}
// }
