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
		seedBuyer(p)

		log.Println("\nseeder selesai.")
		return nil
	})
	if err != nil {
		log.Fatalf("seed: %v", err)
	}
}

// seedBuyer menyisipkan user pembeli dengan id=1 (dipakai header x-user-id).
func seedBuyer(p pkg.Package) {
	if err := p.DB.Exec(
		`INSERT INTO users (id, name, email, password) VALUES (1, ?, ?, ?) ON CONFLICT DO NOTHING`,
		"Budi Santoso", "buyer@warticket.local", "secret",
	).Error; err != nil {
		log.Fatalf("seed buyer: %v", err)
	}
	log.Printf("buyer          : id=1 buyer@warticket.local (x-user-id)")
}
