package example

import "fmt"

func Caller() {
	err := Service1()
	if err != nil {
		fmt.Println(err)
	}
}
