package main

import "fmt"

const NMAX = 20

type tabInt [NMAX]int

func main() {
	var A tabInt
	var n int
	
	baca(&A, &n)
	cetakElemen(A, n)
	cetakInfo(A, n)
}

func baca(A *tabInt, n *int) {
	var input int 
	*n = 0 
	for *n < NMAX {
		fmt.Scan(&input)
		if input <= 0 {
			break
		}
		A[*n] = input
		*n++
	}
}

func cetakElemen(A tabInt, n int) {
		var i int
		
		fmt.Print("Elemen array: ")
		for i = 0; i < n; i++ {
			fmt.Print(A[i], " ")
		}
		fmt.Println()
} 
func maksimum(A tabInt, n int) int {
	var max, i int
	
	max = A[0]
	for i = 1; i < n; i++ {
		if A[i] > max {
			max = A[i]
		}
	}
	return max 
}

func minimum(A tabInt, n int) int {
	var min, i int
	
	min = A[0]
	for i = 1; i < n; i++ {
		if A[i] < min {
			min = A[i]
		}
	}
	return min 
}

func cetakInfo(A tabInt, n int) {
	var maxValue, minValue int
	
	if n == 0 {
		fmt.Println("Tidak ada elemen yang dimasukkan.")
		return
	}
	maxValue = maksimum(A, n)
	minValue = minimum(A ,n)
	fmt.Printf("Nilai maksimum: %d\n", maxValue)
	fmt.Printf("Nilai minimum: %d\n", minValue)
	fmt.Printf("Banyak elemen: %d\n", n)
}