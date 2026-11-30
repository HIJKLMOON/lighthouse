package explore

import "fmt"

func formatBook(name *string) {
	fmt.Printf("FormatBook中的name指针指向的地址: %p\n", name)

	*name = "《" + *name + "》"
}

func getBookName(order int) (name string) {
	bookList := []string{"The Great Gatsby", "To Kill a Mockingbird", "1984", "Pride and Prejudice", "The Catcher in the Rye"}
	defer formatBook(&name)
	fmt.Printf("GetBookName中的name的地址: %p\n", &name)
	return bookList[order]
}

func PrintBookName(order int) {
	fmt.Println(getBookName(order))
}
