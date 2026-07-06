package main

import (
	"fmt"
	"minitask4/search"
)
	

func main() {
	users := []string{"John","Ed", "Peralta", "Sandy", "Mutombo",}

	// result := search.SearchPerson(users, "Peralta")
	// fmt.Println(result)

	var input string
	fmt.Print("Masukan Nama yang ingin dicari : ")
	fmt.Scan(&input)

	result := search.SearchPerson(users, input)

	fmt.Println("Nama berhasil dicari: ", result)

}