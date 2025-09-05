# Algoritma Sudoku

Dokumen ini menjelaskan algoritma yang digunakan dalam game Sudoku ini.

## 1. Pembuatan Papan Puzzle (`game/game.go`)

Proses pembuatan puzzle baru terdiri dari dua langkah utama:

### a. Membuat Solusi Sudoku yang Lengkap

1.  **Papan Kosong:** Proses dimulai dengan papan (board) 9x9 yang kosong.
2.  **Algoritma Backtracking (`solve`):** Sebuah fungsi rekursif digunakan untuk mengisi papan.
    - **Cari Sel Kosong:** Fungsi ini mencari sel pertama yang masih kosong (bernilai 0). Jika tidak ada sel kosong, papan dianggap sudah terisi penuh dan proses selesai.
    - **Coba Angka Acak:** Untuk sel kosong yang ditemukan, fungsi ini mencoba memasukkan angka dari 1 sampai 9 dalam urutan yang acak. Pengacakan ini memastikan bahwa setiap kali game baru dibuat, solusinya akan berbeda.
    - **Validasi (`IsValid`):** Sebelum menempatkan angka, fungsi `IsValid` memeriksa apakah angka tersebut valid di posisi saat ini dengan mengecek:
        - Tidak ada angka yang sama di baris yang sama.
        - Tidak ada angka yang sama di kolom yang sama.
        - Tidak ada angka yang sama di dalam kotak 3x3 yang sama.
    - **Langkah Rekursif:** Jika angka tersebut valid, fungsi `solve` akan memanggil dirinya sendiri untuk melanjutkan pengisian sel kosong berikutnya.
    - **Backtrack (Mundur):** Jika panggilan rekursif tidak menemukan solusi (misalnya, menemui jalan buntu), fungsi akan "mundur" dengan mengosongkan kembali sel yang baru diisi (mengubah nilainya menjadi 0) dan mencoba angka lain dari daftar angka acak.
3.  **Simpan Solusi:** Setelah papan terisi penuh, papan ini disimpan sebagai `solvedBoard`. Ini adalah referensi kunci untuk memvalidasi input pemain nanti.

### b. Membuat Puzzle

1.  **Menghapus Angka:** Setelah memiliki solusi lengkap, program akan membuat puzzle yang bisa dimainkan dengan "melubangi" atau menghapus beberapa angka dari `solvedBoard`.
2.  **Tingkat Kesulitan:** Jumlah angka yang dihapus menentukan tingkat kesulitan. Saat ini, program secara acak menghapus 45 angka dari papan untuk menciptakan puzzle dengan tingkat kesulitan menengah.
3.  **Hasil Akhir:** Hasil dari proses ini adalah dua papan: `puzzleBoard` (yang ditampilkan ke pemain) dan `solvedBoard` (solusi lengkap yang disimpan secara internal).

## 2. Logika Permainan (`main.go`)

Logika utama yang berjalan saat pemain berinteraksi dengan game adalah sebagai berikut:

1.  **Input Pemain:** Program menerima input dalam format `baris kolom angka`.
2.  **Validasi Dasar:** Input diperiksa untuk memastikan baris, kolom, dan angka berada dalam rentang 1-9.
3.  **Perlindungan Angka Asli:** Program memeriksa apakah sel yang dipilih pemain adalah bagian dari puzzle asli (angka yang tidak dihapus). Jika ya, pemain tidak diizinkan untuk mengubahnya.
4.  **Validasi Jawaban:** Ini adalah bagian yang paling cerdas. Daripada menjalankan ulang logika `IsValid` yang kompleks setiap kali pemain memasukkan angka, program hanya perlu **membandingkan angka yang dimasukkan pemain dengan angka yang ada di posisi yang sama pada `solvedBoard`**.
    - Jika angkanya cocok, langkah tersebut benar.
    - Jika tidak, langkah tersebut salah.
5.  **Pembaruan Papan:** Jika langkah pemain benar, `puzzleBoard` akan diperbarui dengan angka tersebut dan ditampilkan kembali ke pemain.
6.  **Kondisi Kemenangan:** Setelah setiap langkah yang benar, program memeriksa apakah `puzzleBoard` sudah identik dengan `solvedBoard`. Jika ya, pemain telah berhasil memecahkan puzzle, dan permainan baru akan dimulai.
