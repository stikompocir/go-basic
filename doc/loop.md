Sekarang, mari kita masuk ke topik besar berikutnya:
  Perulangan (Looping).

  Looping di Go dengan for

  Satu hal yang hebat tentang Go adalah ia hanya
  memiliki satu kata kunci untuk perulangan: for.
  Namun, for ini sangat serbaguna dan bisa digunakan
  dalam beberapa bentuk.

  1. Bentuk `for` Klasik (Seperti di bahasa C/Java)

  Ini adalah bentuk yang paling umum, terdiri dari tiga
  bagian yang dipisahkan oleh titik koma ;:
   * `init`: pernyataan inisialisasi (dijalankan sekali
     sebelum loop dimulai).
   * `condition`: kondisi (diperiksa sebelum setiap
     iterasi).
   * `post`: pernyataan setelah iterasi (dijalankan di
     akhir setiap iterasi).

   1 for i := 0; i < 5; i++ {
   2     fmt.Println("Angka:", i)
   3 }

  2. Bentuk `while`

  Anda bisa menghilangkan init dan post untuk membuat
  for loop bekerja seperti while di bahasa lain.

   1 n := 0
   2 for n < 5 {
   3     fmt.Println("N masih di bawah 5")
   4     n++ // Jangan lupa increment manual
   5 }

  3. Bentuk Perulangan Tak Terbatas (Infinite Loop)

  Jika Anda menghilangkan semuanya, Anda akan
  mendapatkan perulangan tak terbatas. Anda
  memerlukan break untuk keluar dari loop ini.

   1 for {
   2     fmt.Println("Ini akan berjalan
     selamanya!")
   3     // Perlu ada kondisi `if` dengan
     `break` untuk berhenti.
   4     break
   5 }
