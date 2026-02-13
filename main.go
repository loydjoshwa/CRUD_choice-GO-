package main

import "fmt"

func CRUD() {
	for {
		fmt.Println("select any one number...")
		fmt.Println("1.create")
		fmt.Println("2.read")
		fmt.Println("3.update")
		fmt.Println("4.delete")
		fmt.Println("5.exist")
		fmt.Print("please select any one : ")
		var choice int
		fmt.Scanln(&choice)
		switch choice {
		case 1:
			fmt.Println("create selected")
		case 2:
			fmt.Println("read selected")
		case 3:
			fmt.Println("update selected")
		case 4:
			fmt.Println("delete selected")
		case 5:
			fmt.Println("your existed")
			return
		default:
			fmt.Println("invalid choice. please try again")
		}
	}
}
func main() {
	CRUD()
}
