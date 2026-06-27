# Stability Team Technical Test Solution

This repository contains my solution for the Task Manager API technical test.

## Objective

The objective of this technical assessment was to improve the stability and correctness of the existing system by identifying issues, fixing bugs, improving error handling, and following REST API best practices.

## Setup

Install dependencies:
go mod tidy

Run the server:
go run main.go

Server will run at:
http://localhost:3000

## Available Endpoints

GET /tasks  
GET /tasks/:id  
POST /tasks  
DELETE /tasks/:id

## Stability & Correctness Improvements

| No | File | Before | After | Reason |
|----|------|--------|-------|--------|
| 1 | `store/task_store.go` | `GetTaskByID()` mengembalikan `&t` | Mengembalikan pointer ke elemen slice (`&Tasks[i]`) | Menghindari bug pointer pada variabel loop sehingga data yang dikembalikan benar. |
| 2 | `store/task_store.go` | Tidak ada proteksi akses data | Menambahkan `sync.RWMutex` pada operasi baca/tulis | Mencegah race condition ketika ada banyak request secara bersamaan. |
| 3 | `store/task_store.go` | `GetAllTasks()` mengembalikan slice asli | Mengembalikan salinan (copy) slice | Mencegah modifikasi data dari luar store. |
| 4 | `store/task_store.go` | `AddTask()` langsung menambah data | Menambahkan validasi ID duplikat dan mengembalikan `error` | Menjaga konsistensi data dan mencegah task dengan ID yang sama. |
| 5 | `store/task_store.go` | `DeleteTask()` tidak mengembalikan hasil | Mengembalikan `bool` (`true/false`) | Handler dapat mengetahui apakah task berhasil dihapus atau tidak. |
| 6 | `handlers/task_handlers.go` | Error `strconv.Atoi()` diabaikan | Menambahkan validasi ID dan mengembalikan `400 Bad Request` | Mencegah input ID yang tidak valid diproses sebagai `0`. |
| 7 | `handlers/task_handlers.go` | Task tidak ditemukan mengembalikan `200 OK` | Mengembalikan `404 Not Found` | Menyesuaikan dengan standar REST API. |
| 8 | `handlers/task_handlers.go` | `BodyParser` langsung mengembalikan error internal | Mengembalikan `400 Bad Request` dengan pesan yang jelas | Meningkatkan keamanan dan konsistensi respons API. |
| 9 | `handlers/task_handlers.go` | Tidak ada validasi request body | Menambahkan validasi `Title` tidak boleh kosong | Memastikan data yang disimpan valid. |
| 10 | `handlers/task_handlers.go` | POST selalu berhasil | Menangani error dari `AddTask()` dan mengembalikan `409 Conflict` jika ID sudah ada | Mencegah duplikasi data. |
| 11 | `handlers/task_handlers.go` | POST mengembalikan `200 OK` | Mengembalikan `201 Created` | Mengikuti standar REST API untuk proses pembuatan data. |
| 12 | `handlers/task_handlers.go` | DELETE selalu mengembalikan sukses | Mengembalikan `404 Not Found` jika task tidak ditemukan | Memberikan respons yang lebih akurat kepada client. |
| 13 | `main.go` | Tidak ada endpoint `/` | Menambahkan endpoint root (`GET /`) | Memudahkan pengecekan bahwa API berjalan tanpa menampilkan `Cannot GET /`. |

## HTTP Status Code Improvements

| Endpoint | Before | After |
|----------|--------|-------|
| `GET /tasks` | 200 | 200 |
| `GET /tasks/:id` | 200 meskipun data tidak ada | 200 / 404 / 400 |
| `POST /tasks` | 200 | 201 / 400 / 409 |
| `DELETE /tasks/:id` | Selalu 200 | 200 / 404 / 400 |

## Summary

- Fixed pointer handling in `GetTaskByID()`.
- Added thread safety using `sync.RWMutex`.
- Improved request validation and error handling.
- Prevented duplicate task IDs.
- Corrected HTTP status codes to follow REST API conventions.
- Improved delete operation feedback.
- Added root endpoint for API health check.