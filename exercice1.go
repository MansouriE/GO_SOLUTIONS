package main
import "fmt"

// trouverMaxMin retourne le maximum et le minimum d'un tableau d'entiers de taille 5
func trouverMaxMin(tableau [5]int) (int, int) {
    max := tableau[0]
    min := tableau[0]

    for i := 1; i < len(tableau); i++ {
        if tableau[i] > max {
            max = tableau[i]
        }
        if tableau[i] < min {
            min = tableau[i]
        }
    } 

    return max, min
}


func main() {
    nombres := [5]int{4, 45, 73, 59, 33}

    max, min := trouverMaxMin(nombres)

	fmt.Printf("Le nombre maximum est : %v\n", max)
	fmt.Printf("Le nombre minimum est : %v\n", min)
}