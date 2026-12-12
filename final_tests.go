// final test 1
// package main
// import (
// 	"fmt"
// 	"time"
// )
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
// 	total_cop := int((num_0-float64(total_rub))*100 + 0.5)
// 	fmt.Printf("Уважаемый, %s %s %s, доводим до вашего сведения, что бухгалтерия сформировала документы по факту выполненной вами работы.\n", surname, name, father_name)
// 	fmt.Printf("Дата подписания договора: %s. Просим вас подойти в офис в любое удобное для вас время в этот день.\n", data_new)
// 	fmt.Printf("Общая сумма выплат составит %d руб. %d коп.\n", total_rub, total_cop)
// 	fmt.Print("\n")
// 	fmt.Print("С уважением,\nГл. бух. Иванов А.Е.")
// }

// final 2
// package main
// import "fmt"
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

// final 3
// package main
// import (
// 	"errors"
// 	"strings"
// 	"unicode/utf8"
// )
// var (
// 	error1 = errors.New("исправь свой ответ, а лучше ложись поспать")
// )
// var (
// 	now = TimeNow()
// )
// func currentDayOfTheWeek() string {
// 	day := now.Weekday()
// 	switch day.String() {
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
// func dayOrNight() string {
// 	hours := now.Hour()
// 	StartOfDay := 10
// 	EndOfDay := 22
// 	if hours < StartOfDay || hours > EndOfDay {
// 		return "Ночь"
// 	}
// 	return "День"
// }
// func nextFriday() int {
// 	day := int(now.Weekday())
// 	CntToFriday := (5 - day + 7) % 7
// 	return CntToFriday
// }
// func CheckCurrentDayOfTheWeek(answer string) bool {
// 	if strings.ToLower(answer) == strings.ToLower(currentDayOfTheWeek()) {
// 		return true
// 	}
// 	return false
// }
// func CheckNowDayOrNight(answer string) (bool, error) {
// 	if utf8.RuneCountInString(answer) != 4 {
// 		return false, error1
// 	}
// 	if strings.ToLower(answer) == strings.ToLower(dayOrNight()) {
// 		return true, nil
// 	}
// 	return false, nil
// }

// final 4
// package main
// import (
// 	"fmt"
// 	"sort"
// 	"strings"
// )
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

// final 5
// package main
// import "fmt"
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
