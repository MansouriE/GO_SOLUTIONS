package main
import "fmt"

// inverserTab retourne un tableau inversé de taille fixe [4]int
func inverserTab(tableau [4]int) [4]int {
    var tableauInverse [4]int
    for i := 0; i < len(tableau); i++ {
        tableauInverse[i] = tableau[len(tableau)-1-i]
    }
    return tableauInverse
}

func main() {
    nombres := [4]int{1, 2, 3, 4}

    tableauInverse := inverserTab(nombres)

    fmt.Printf("Le tableau inversé est : %v\n", tableauInverse)
}
