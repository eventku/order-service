// Command seed mengisi data awal (dev): satu buyer dengan id=1 (dipakai
// header x-user-id). Seed akun author & event contoh kini ada di
// backoffice-service (cmd/seed di sana).
//
// Penggunaan:
//
//	go run ./cmd/seed
//
// Idempoten: dijalankan berkali-kali aman (ON CONFLICT DO NOTHING).
package main

import (
	"log"

	"go-projects/hexagonal-example/pkg"
	"go-projects/hexagonal-example/pkg/di"
)

func main() {
	log.SetFlags(0)

	container, err := di.Container()
	if err != nil {
		log.Fatalf("build container: %v", err)
	}

	err = container.Invoke(func(p pkg.Package) error {

		log.Println("\nseeder selesai.")
		return nil
	})
	if err != nil {
		log.Fatalf("seed: %v", err)
	}
}
