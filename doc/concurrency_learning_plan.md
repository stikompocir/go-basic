# Rencana Materi: Konkurensi di Go

Setelah memahami bagaimana Go menstrukturkan data, langkah selanjutnya yang paling fundamental adalah **Konkurensi (Concurrency)**. Ini adalah kekuatan utama Go dan alasan utama popularitasnya.

Moto terkenal Go terkait konkurensi adalah:

> "Don't communicate by sharing memory; share memory by communicating."

Artinya, Go mendorong pengiriman data antar proses melalui "saluran" yang aman, bukan dengan mengunci data agar aman diakses oleh banyak thread.

### Rencana Materi

Topik besar ini akan dipecah menjadi beberapa bagian penting:

1.  **Goroutines**: Mempelajari cara kerja "thread" super ringan yang dikelola oleh Go runtime. Kita akan melihat betapa mudahnya memulai ribuan goroutine tanpa membebani sistem.

2.  **Channels**: Memahami "pipa" atau "saluran" yang digunakan oleh goroutine untuk berkomunikasi dan mengirim data satu sama lain secara aman.

3.  **Sinkronisasi dengan Channels**: Melihat bagaimana channel secara alami dapat digunakan untuk menunggu sebuah proses selesai, menggantikan mekanisme *lock* yang rumit.

4.  **Buffered vs. Unbuffered Channels**: Membedah perbedaan antara channel yang harus langsung diterima datanya (unbuffered) dan channel yang bisa menampung beberapa data (buffered).

5.  **`select` Statement**: Mempelajari cara untuk menunggu dan merespons dari beberapa channel sekaligus, sebuah kontrol struktur yang sangat kuat untuk konkurensi.

6.  **Pola Konkurensi Umum**: Setelah memahami dasar-dasarnya, kita akan melihat beberapa pola desain yang umum dan kuat, seperti:
    -   **Worker Pools**: Membatasi jumlah pekerjaan yang berjalan bersamaan untuk mengontrol sumber daya.
    -   **Fan-in, Fan-out**: Menyebar pekerjaan ke banyak goroutine dan mengumpulkan hasilnya kembali ke satu channel.
    -   **Rate Limiting**: Mengontrol laju eksekusi proses.

Topik ini akan membuka cara pandang baru tentang bagaimana menulis program yang efisien dan skalabel, terutama untuk aplikasi jaringan, server, dan pemrosesan data.
