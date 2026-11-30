package explore

import (
	"fmt"
)

type Furniture struct {
	name  string
	price int
}

func setFurniturePriceAttr(furnitureName []string, priceBase int) map[string]Furniture {
	var furnitureData map[string]Furniture = make(map[string]Furniture, 5)
	for i, furniture := range furnitureName {
		furnitureData[furniture] = Furniture{name: furniture, price: priceBase * 20 * i}
	}
	return furnitureData
}

func chooseFurniture(data map[string]Furniture, order []string, ch chan Furniture) {
	defer close(ch)
	for _, v := range order {
		ch <- data[v]
		fmt.Println(v + "已放入通道")
	}
}

func PrintFurnitureName(order int) {
	var furnitures []string = make([]string, 0, 5)
	furnitures = append(furnitures, "Sofa", "Table", "Chair", "Bed", "Wardrobe")

	var data map[string]Furniture = setFurniturePriceAttr(furnitures, 12)

	furnitureChannel := make(chan Furniture, 5)

	go chooseFurniture(data, []string{"Sofa", "Chair", "Bed"}, furnitureChannel)

	fmt.Println("直接返回")

	for furniturePrice := range furnitureChannel {
		fmt.Println(furniturePrice)
	}
}
