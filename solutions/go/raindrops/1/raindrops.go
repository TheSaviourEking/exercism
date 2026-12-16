package raindrops
import "fmt"
import "strconv"

func Convert(number int) string {
	// panic("Please implement the Convert function")
	fmt.Println(number)
	c := ""
	if number % 3 == 0 {
		c += "Pling"
	}
	if number % 5 == 0 {
		c += "Plang"
	}
	if number % 7 == 0 {
		c += "Plong"
	}

	// if number % 3 != 0 && number % 5 != 0 && number % 7 != 0 {
	// 	c = strconv.Itoa(number)
	// }

	if c == "" {
		c = strconv.Itoa(number)
	}

	fmt.Println(c)
	return c
}
