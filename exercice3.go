package main
import "fmt"

func estTrier(tab []int) bool {
	for i := 0; i < len(tab) - 1; i++ {
		if tab[i] > tab[i+1] {
			return false
		}
	}

	return true
}

func main() {
	nombres := []int{1, 2, 2, 3, 5}
	nombres2 := []int{2, 2, 5, 1, 3, 4, 2}

	fmt.Printf("Le tableau est trié ? %v\n", estTrier(nombres))
	fmt.Printf("Le tableau est trié ? %v\n", estTrier(nombres2))
}