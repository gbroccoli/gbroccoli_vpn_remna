package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Jolymmiles/remnawave-api-go/api"
	remapi "github.com/Jolymmiles/remnawave-api-go/v2/api"
)

func main() {
	ctx := context.Background()

	baseClient, _ := remapi.NewClient(
		"https://m.gbroccoli.ru",
		remapi.StaticToken{Token: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1dWlkIjoiODM5ZjIzNmEtNjJkMy00NTJmLTllZGUtOTBkOTViMGUwYTI4IiwidXNlcm5hbWUiOm51bGwsInJvbGUiOiJBUEkiLCJpYXQiOjE3NjY2MzczNTEsImV4cCI6MTA0MDY1NTA5NTF9.q8x08utd2L8FHhlCakZh9-memQZMrk0yEsMvub4NdHY"},
	)

	client := remapi.NewClientExt(baseClient)
	result, err := client.Users().GetAllUsers(ctx, 100, 0)
	if err != nil {
		log.Fatal(err)
	}

	if okResult, ok := result.(*api.); ok {
		for _, user := range okResult.
	}
}
