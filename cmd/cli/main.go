package main

import (
	"context"
	"crypto/rand"
	"fmt"

	"github.com/ArtuoS/hypno-db/internal/commands/insert"
	"github.com/ArtuoS/hypno-db/internal/config"
	"github.com/ArtuoS/hypno-db/internal/container"
	"github.com/google/uuid"
)

type User struct {
	ID   string
	Name string
}

func main() {
	cfg := config.NewConfig("/mnt/e/database")
	cfg.AddModel("users", &User{})

	cmd := insert.NewCommand(cfg, ctnr)
	for range 5 {
		err := cmd.Execute(context.Background(), insert.InsertModel{
			Table: "users",
			Properties: []insert.Propertie{
				{
					Name:      "ID",
					Value:     uuid.NewString(),
					FieldType: insert.Text,
				},
				{
					Name:      "Name",
					Value:     rand.Text(),
					FieldType: insert.Text,
				}
			},
		})
		if err != nil {
			fmt.Println(err)
		}
	}

}
