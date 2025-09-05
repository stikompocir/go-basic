package main

import "fmt"

func main() {
	// Map yang menyimpan status dari sebuah sistem.
	// Nilai string kosong adalah nilai yang valid, artinya "tidak ada error".
	systemStatus := map[string]string{
		"system": "online",
		"error":  "", // Kunci 'error' ada, dengan nilai string kosong
	}

	fmt.Println("---\n Skenario 1: Kunci 'error' (nilainya string kosong) ---")

	// Mengambil langsung
	val1 := systemStatus["error"]
	fmt.Printf("Ambil langsung: Nilai = '%s'. (Tidak bisa membedakan!)\n", val1)

	// Menggunakan comma ok
	val2, ok2 := systemStatus["error"]
	if ok2 {
		fmt.Printf("Comma ok: Nilai = '%s', ok = %t. (Jelas bahwa kuncinya ADA)\n", val2, ok2)
	} else {
		// Baris ini tidak akan dijalankan
		fmt.Println("Comma ok: Kunci tidak ada.")
	}

	fmt.Println("\n---\n Skenario 2: Kunci 'host' (kunci tidak ada) ---")

	// Mengambil langsung
	val3 := systemStatus["host"]
	fmt.Printf("Ambil langsung: Nilai = '%s'. (Hasilnya sama persis!)\n", val3)

	// Menggunakan comma ok
	val4, ok4 := systemStatus["host"]
	if ok4 {
		// Baris ini tidak akan dijalankan
		fmt.Printf("Comma ok: Nilai = '%s', ok = %t.\n", val4, ok4)
	} else {
		fmt.Printf("Comma ok: Kunci tidak ada, ok = %t. (Jelas bahwa kuncinya TIDAK ADA)\n", ok4)
	}
}
