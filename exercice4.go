package main
import "fmt"

func trouverDeuxiemeMax(tab []int) int {
    if len(tab) < 2 {
        fmt.Println("Le tableau doit contenir au moins deux éléments.")
        return -1
    }

    max, deuxiemeMax := tab[0], tab[0]

    for i := 0; i < len(tab); i++ {
        if tab[i] > max {
            deuxiemeMax = max
            max = tab[i]
        } else if tab[i] > deuxiemeMax && tab[i] != max {
            deuxiemeMax = tab[i]
        }
    }

    return deuxiemeMax
}

func main() {
    var nombre int
    fmt.Print("Combien de nombres allez-vous entrer ? ")
    fmt.Scan(&nombre)

    if nombre < 2 {
        fmt.Println("Il faut au moins 2 nombres.")
        return
    }

    var nombres []int 
    fmt.Println("Entrez les nombres :")
    for i := 0; i < nombre; i++ {
        var num int
        fmt.Scan(&num)
        nombres = append(nombres, num) 
    }

    deuxiemeMax := trouverDeuxiemeMax(nombres)
    if deuxiemeMax != -1 {
        fmt.Printf("Le deuxième plus grand nombre est : %v\n", deuxiemeMax)
    }
}