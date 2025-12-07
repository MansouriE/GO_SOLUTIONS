package main
import "fmt"
import "strings"

func compterVoyelles(mot string) int {
    mot = strings.ToLower(mot)
    voyelles := "aeiouy"
    count := 0

    for i := 0; i < len(mot); i++ {
        for j := 0; j < len(voyelles); j++ {
            if mot[i] == voyelles[j] {
                count++
                break
            }
        }
    }

    return count
}

func main() {
    var mot string
    fmt.Print("Entrez un mot : ")
    fmt.Scanln(&mot)

    fmt.Printf("Nombre de voyelles : %d\n", compterVoyelles(mot))
}