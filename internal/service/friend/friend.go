package friend

import (
	"fmt"

	"example.com/shared/util/strutil"
)

func GetName() string {
	data := "best"
	return strutil.ToUpper(data)
}

func main() {
	fmt.Println(GetName())
}
