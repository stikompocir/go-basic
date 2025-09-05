Baik, mari kita masuk ke Slice. Ini adalah salah satu tipe
  data yang paling penting dan sering digunakan di Go.

  Slice adalah cara yang fleksibel dan efisien untuk bekerja
  dengan kumpulan data. Anggap saja slice sebagai "tampilan"
  atau "jendela" ke sebuah array yang ada di belakangnya
  (underlying array).

  Karakteristik utama Slice:
   1. Ukuran Dinamis: Tidak seperti array, ukuran slice bisa
      berubah. Anda bisa menambah atau mengurangi elemen.
   2. Reference Type: Saat Anda memberikan slice ke sebuah
      fungsi, yang disalin hanyalah "header" dari slice
      tersebut, bukan seluruh datanya. Artinya, jika Anda
      mengubah data di dalam slice melalui fungsi, data
      aslinya akan ikut berubah.
   3. Punya `length` dan `capacity`:
       * Length (Panjang): Jumlah elemen yang ada di dalam
         slice saat ini.
       * Capacity (Kapasitas): Jumlah elemen yang bisa
         ditampung oleh underlying array-nya, dihitung dari
         awal slice.

  Mari kita buat contoh untuk melihat semua ini beraksi. Saya
   akan membuat file example10_slice.go


