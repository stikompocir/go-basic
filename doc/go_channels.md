# Konkurensi di Go: Channels

Menggunakan `time.Sleep` untuk menunggu goroutine adalah praktik yang buruk. Cara yang benar dan idiomatik di Go untuk sinkronisasi adalah menggunakan **Channels**.

### Apa itu Channel?

Sebuah **channel** adalah sebuah "pipa" atau "saluran" yang menghubungkan goroutine-goroutine. Anda bisa mengirim nilai ke dalam channel dari satu goroutine dan menerima nilai tersebut di goroutine lain. Fitur terpentingnya adalah kemampuan untuk **menyinkronkan** eksekusi.

**Membuat Channel**
`ch := make(chan TipeData)`

**Operasi Dasar**
Operator `<-` digunakan untuk mengirim dan menerima.
1.  **Mengirim (Send)**: `ch <- nilai` (Panah ke arah channel)
2.  **Menerima (Receive)**: `variabel := <-ch` (Panah keluar dari channel)

### Sifat Alami Channel: Blocking

Secara default, channel bersifat **unbuffered**. Ini berarti:
-   Operasi **mengirim** akan **memblokir (menunggu)** sampai ada goroutine lain yang siap **menerima**.
-   Operasi **menerima** akan **memblokir (menunggu)** sampai ada goroutine lain yang **mengirim** nilai.

Perilaku "blocking" inilah yang menjadi kunci sinkronisasi di Go. Ini adalah titik temu (rendezvous point) bagi para goroutine.

---

### Contoh: Sinkronisasi dengan Channel

Berikut adalah cara yang benar untuk membuat `main` menunggu goroutine selesai.

**Ide:**
1.  `main` membuat sebuah channel.
2.  `main` memberikan channel tersebut ke goroutine baru.
3.  Setelah goroutine selesai bekerja, ia mengirim sinyal melalui channel.
4.  `main` memblokir eksekusinya sampai menerima sinyal tersebut.

```go
package main

import (
	"fmt"
	"time"
)

func say(text string, doneChan chan bool) {
	for i := 0; i < 3; i++ {
		fmt.Println(text)
		time.Sleep(100 * time.Millisecond)
	}
	
	// Setelah selesai, kirim sinyal 'true' ke channel
	fmt.Println("Goroutine finished, sending signal...")
	doneChan <- true
}

func main() {
	// 1. Buat channel dengan tipe bool
	done := make(chan bool)

	// 2. Jalankan goroutine dan berikan channel-nya
	go say("Hello from goroutine!", done)

	fmt.Println("Hello from main function! Waiting for goroutine to finish...")

	// 3. Tunggu (blokir) di sini sampai menerima nilai dari channel 'done'
	<-done

	fmt.Println("Signal received. Main function finished.")
}
```

**Alur Eksekusi:**
1.  `main` membuat channel `done`.
2.  Goroutine `say` diluncurkan.
3.  `main` langsung menuju baris `<-done` dan **berhenti/menunggu**.
4.  Goroutine `say` berjalan dan mencetak pesannya.
5.  Setelah selesai, `say` mengirim nilai `true` ke channel `done`.
6.  `main` yang sedang menunggu, menerima nilai tersebut dan tidak lagi diblokir.
7.  `main` melanjutkan eksekusi dan program berakhir dengan bersih.

Ini adalah cara yang aman, efisien, dan idiomatik untuk melakukan sinkronisasi di Go.
