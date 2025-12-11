package main

type Vehicule interface {
    ToString() string
}

type Voiture struct {
    Marque string
}

type Camion struct {
    Marque string
}

type Moto struct {
    Marque string
}

func (v Voiture) ToString() string {
    return "Voiture : " + v.Marque
}

func (c Camion) ToString() string {
    return "Camion : " + c.Marque
}

func (m Moto) ToString() string {
    return "Moto : " + m.Marque
}

func main() {
    var v1 Vehicule = Voiture{Marque: "Ferrari"}
    var v2 Vehicule = Camion{Marque: "Mercedes"}
    var v3 Vehicule = Moto{Marque: "Yamaha"}

    println(v1.ToString())
    println(v2.ToString())
    println(v3.ToString())
}
