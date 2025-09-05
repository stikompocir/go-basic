package main

import "fmt"

func main() {
	// --- Integers (Bilangan Bulat) ---

	// int & uint: Ukurannya tergantung pada sistem (32 atau 64 bit).
	// Ini adalah tipe integer yang paling umum digunakan.
	var defaultInt int = -100
	var defaultUint uint = 100
	fmt.Printf("Default int: %d, Tipe: %T\n", defaultInt, defaultInt)
	fmt.Printf("Default uint: %d, Tipe: %T\n", defaultUint, defaultUint)

	// --- Tipe Integer Spesifik ---
	// Kita bisa menentukan ukuran bit secara eksplisit.
	var smallInt int8 = 127 // int8: -128 to 127
	var smallUint uint8 = 255 // uint8: 0 to 255
	fmt.Printf("int8: %d, Tipe: %T\n", smallInt, smallInt)
	fmt.Printf("uint8: %d, Tipe: %T\n", smallUint, smallUint)

	// --- Alias Tipe: byte dan rune ---

	// byte adalah alias (nama lain) untuk uint8.
	// Biasanya digunakan untuk merepresentasikan data biner atau karakter ASCII.
	var myByte byte = 'A' // Karakter A dalam ASCII adalah 65
	fmt.Printf("Byte (karakter): %c, Tipe: %T, Nilai asli: %d\n", myByte, myByte, myByte)

	// rune adalah alias untuk int32.
	// Digunakan untuk merepresentasikan karakter Unicode (bisa karakter apa saja).
	var myRune rune = 'Φ' // Karakter Yunani Phi
	fmt.Printf("Rune (karakter): %c, Tipe: %T, Nilai asli: %d\n", myRune, myRune, myRune)

	// --- Floating-Point (Bilangan Desimal) ---
	var pi float32 = 3.14159
	var gravity float64 = 9.80665 // float64 lebih presisi dan merupakan default
	fmt.Printf("float32: %f, Tipe: %T\n", pi, pi)
	fmt.Printf("float64: %f, Tipe: %T\n", gravity, gravity)

	// --- Tipe Kompleks (Bonus) ---
	var complexNum complex128 = 3 + 4i
	fmt.Printf("Bilangan Kompleks: %v, Tipe: %T\n", complexNum, complexNum)
}
