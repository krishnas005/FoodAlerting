package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"foodalert/internal/apperr"
	"foodalert/internal/config"
	"foodalert/internal/database"
	"foodalert/internal/store"

	"golang.org/x/crypto/bcrypt"
)

const accountsFile = "demo-accounts.json"

type accounts struct {
	Password string            `json:"password"`
	Owners   map[string]string `json:"owners"` // restaurant name to owner email
}

func readAccounts() (a accounts, err error) {
	data, err := os.ReadFile(accountsFile)
	if err == nil {
		err = json.Unmarshal(data, &a)
	}
	if err != nil {
		return a, fmt.Errorf(`%s: %w (expected {"password": "...", "owners": {"Restaurant name": "email"}})`, accountsFile, err)
	}
	if len(a.Password) < 8 {
		return a, fmt.Errorf("%s: the password needs at least 8 characters", accountsFile)
	}
	for _, r := range restaurants {
		a.Owners[r.name] = strings.ToLower(strings.TrimSpace(a.Owners[r.name]))
		if a.Owners[r.name] == "" {
			return a, fmt.Errorf("%s: no owner email for %q", accountsFile, r.name)
		}
	}
	return a, nil
}

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg := config.Load(".env")
	logins, err := readAccounts()
	if err != nil {
		return err
	}
	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := database.Migrate(ctx, db); err != nil {
		return err
	}
	data := store.New(db)
	hash, err := bcrypt.GenerateFromPassword([]byte(logins.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	for _, r := range restaurants {
		owner, err := data.CreateUser(ctx, r.owner, logins.Owners[r.name], string(hash), "owner")
		if errors.Is(err, apperr.ErrEmailTaken) {
			fmt.Println("already seeded:", r.name)
			continue
		}
		if err != nil {
			return err
		}
		created, err := data.CreateRestaurant(ctx, owner.ID, store.Restaurant{
			Name: r.name, Cuisine: r.cuisine, Address: r.address, Description: r.description, ImageURL: image(r.image),
		})
		if err != nil {
			return err
		}
		for _, d := range r.dishes {
			_, err := data.CreateItem(ctx, store.MenuItem{
				RestaurantID: created.ID, Name: d.name, Category: d.category, FoodType: d.foodType,
				PricePaise: d.rupees * 100, Description: d.description, ImageURL: image(d.image), IsAvailable: !d.soldOut,
			})
			if err != nil {
				return err
			}
		}
		fmt.Printf("added %s (owner %s) with %d dishes\n", r.name, logins.Owners[r.name], len(r.dishes))
	}
	return nil
}

func image(key string) *string {
	if url, ok := images[key]; ok {
		return &url
	}
	return nil
}
