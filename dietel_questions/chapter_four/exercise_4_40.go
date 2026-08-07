package main

import "fmt"

func main (){
    currentPopulation := 8300000000.0
    rate := 0.85
    var populationIncrease float64
    var nextYearPopulation float64

    fmt.Print("Year")
    fmt.Print("     ")
    fmt.Print("Population Increase")
    fmt.Print("     ")
    fmt.Println("Current Population")

    count:= 1
    for count <= 75 {
        nextYearPopulation = currentPopulation * (1 + rate)
        populationIncrease = nextYearPopulation - currentPopulation
        currentPopulation = nextYearPopulation
        fmt.Print(count)
        fmt.Print("     ")
        fmt.Print(populationIncrease)
        fmt.Print("     ")
        fmt.Println(currentPopulation)
        count = count + 1
    }
    
}

