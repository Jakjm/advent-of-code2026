package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
)

func three_most_frequent(list []int64) (first int64, second int64, third int64){
    var m map[int64]int64
    m = make(map[int64]int64)
    n := len(list)
    firstCount := int64(0)
    secondCount := int64(0)
    thirdCount := int64(0)
    for i := 0; i < n; i++ {
        element := list[i]
        _, ok := m[element]
        var count int64
        if ok {
            count = m[element] + 1
        } else {
            count = 1
        }
        m[element] = count
        if count > firstCount {
            if firstCount == 0 {
                first = element
            } else if first != element {
		if second == element {
			second = first
			secondCount = firstCount
		} else if second != element {
			third = second
			thirdCount = secondCount
			second = first
			secondCount = firstCount
		}
                first = element
            }
            firstCount = count
        } else if count > secondCount {
            if secondCount == 0 {
                second = element
            } else if second != element {
                third = second
                second = element
                thirdCount = secondCount
            }
            secondCount = count
        } else if count > thirdCount {
            third = element
            thirdCount = count
        }
    }
    return
}

func main() {
    list := []int64{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}
    a, b, c := three_most_frequent(list)
    product := a * b * c
    fmt.Printf("Product=%d\n", product)


    file, err := os.Open("input.txt")
    if err != nil {
        panic(err)
    }

    scanner := bufio.NewScanner(file)
    newList := []int64{}
    for scanner.Scan() {
        str := scanner.Text()
        n, _ := strconv.Atoi(str)
        newList = append(newList, int64(n))
    }
    a, b, c = three_most_frequent(newList)
    product = a * b * c
    fmt.Printf("Product=%d\n", product)
}
