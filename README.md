# inertia-panel-go

Modul Go untuk [inertia-panel](https://github.com/alfianm/inertia-panel), panel admin ala Filament untuk Laravel Go. Modul `panel` berisi struct skema yang sama dengan crate di [inertia-panel-rust](https://github.com/alfianm/inertia-panel-rust) dan hanya memakai standard library.

```bash
go get github.com/alfianm/inertia-panel-go
```

| Folder | Isi |
|---|---|
| `.` | modul `panel` |
| `examples/users/` | resource Users lengkap (dipakai tes dan server demo) |
| `examples/devserver/` | backend Inertia kecil untuk mencoba UI tanpa Laravel |
| `testdata/contract/` | salinan skema dan fixture dari inertia-panel-rust; tes memastikan JSON modul ini sama persis |
| `docs/` | [laravel-go.md](docs/laravel-go.md): cara memasang di Laravel Go. Kode penghubungnya belum dites di aplikasi Laravel Go sungguhan |

## Coba server demo

Butuh Node 20+, Go 1.22+, dan clone repo [inertia-panel](https://github.com/alfianm/inertia-panel) di sebelah repo ini.

```bash
cd ../inertia-panel/react
npm install
npm run playground:build

cd ../../inertia-panel-go
go run ./examples/devserver
# buka http://localhost:8080/admin/users
```

## Tes

```bash
go test ./...
```

Jangan ubah `testdata/contract/` dengan tangan. Perbarui lewat `contract/update.sh` di repo inertia-panel.
